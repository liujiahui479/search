package ecpmcompute

import (
	"context"
	"fmt"
	"math"

	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/bidcoefficientdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/mix/auctionprice"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
)

// @TYPE: mapping
type ECPMCompute struct {
	*model.FrameMappingLogic

	TokenKV        *tokendb.MysqlKV                   `inject:"tokenKV"`
	Bidcoefficient *bidcoefficientdb.BidCoefficientDB `inject:"bid_coeff_db"`

	ECPMFactor *ECPMFactor
}

func (e *ECPMCompute) InitLogic(name string, config map[string]string) (any, error) {
	e.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	e.MappingFunc = e.ComputeScores
	if err := apollo.Monitoring("application", "ecpm_factor", apollo.ParseAsJSON[ECPMFactor], &e.ECPMFactor); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *ECPMCompute) ComputeScores(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	e.computeEcpmScores(ctx, requestCtx, items)
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.BiddingList = items
	return nil
}

func (e *ECPMCompute) computeEcpmScores(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) []*model.FrameItem {
	zoneID := requestCtx.GetBizContext().ZoneID
	ecpmCalExpFlag := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.EcpmExpFlag
	for _, item := range items {
		e.computeEcpmScore(ctx, requestCtx, item, zoneID, ecpmCalExpFlag)
	}
	return items
}

func (e *ECPMCompute) computeEcpmScore(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, zoneID int64, ecpmCalExpFlag string) {
	bizItem := item.GetBizItem()
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	ecpmScore, factBidPrice, factCtr := e.computeEcpm(ctx, requestCtx, item, ecpmCalExpFlag)

	pandoraItem.OriginECPM = ecpmScore

	if pandoraItem.RTABidCoefficient > 0 {
		ecpmScore *= pandoraItem.RTABidCoefficient
		factBidPrice *= pandoraItem.RTABidCoefficient
	} else if pandoraItem.MobileCoefficient > 0 {
		ecpmScore *= pandoraItem.MobileCoefficient
		factBidPrice *= pandoraItem.MobileCoefficient
		pandoraItem.RankFactor.MobileCoefficient = pandoraItem.MobileCoefficient
	}

	if st := e.TokenKV.UserSupport(item.GetBizItem().UserID); st != nil && st.ECPM > 0 && requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		ecpmScore *= st.ECPM
		factBidPrice *= st.ECPM
		pandoraItem.RankFactor.SupportECPM = st.ECPM
		statsd.Increment(fmt.Sprintf("%s.rank.support_new.ecpm.type.user.id.%d.value.%d.count", zae.Service(), bizItem.UserID, int(st.ECPM*text.N1K)))
	}
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed || bizItem.BidType == plutusModel.BidTypeOCPM || bizItem.BidType == plutusModel.BidTypeOCPC {
		if coeff, ok := e.Bidcoefficient.Get(zoneID, requestCtx.GetBizContext().ChannelID, bizItem.UserID, requestCtx.GetBizContext().ThirdZoneID,
			requestCtx.GetBizContext().BundleID); ok && coeff > 0 {
			ecpmScore *= coeff
			factBidPrice *= coeff
			pandoraItem.RankFactor.Bidcoefficient = coeff
		}
	}
	if pandoraItem.NewInstallRetarget.Mark && e.ECPMFactor != nil && e.ECPMFactor.NewInstallECPM > 0 {
		ecpmScore = e.ECPMFactor.NewInstallECPM
		factBidPrice = e.ECPMFactor.NewInstallECPM
		pandoraItem.RankFactor.NewInstallECPM = e.ECPMFactor.NewInstallECPM
	} else if pandoraItem.Retention.Mark && e.ECPMFactor != nil && e.ECPMFactor.RetentionWeight > 0 {
		ecpmScore *= e.ECPMFactor.RetentionWeight
		factBidPrice *= e.ECPMFactor.RetentionWeight
		pandoraItem.RankFactor.Retention = e.ECPMFactor.RetentionWeight
	}

	pandoraItem.EcpmScore = ecpmScore
	pandoraItem.FactBidPrice = factBidPrice
	pandoraItem.FactCtr = factCtr
	pandoraItem.FactCvr = -1
}

func (e *ECPMCompute) computeEcpm(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, ecpmCalExpFlag string) (float64, float64, float64) {
	ocpmSecondBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPMSecondBidFloor
	var ecpmScore, factBidPrice, factCtr float64
	bizItem := item.GetBizItem()
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ecpmScoreZero, ecpmScoreNotZero, ecpmScoreZeroFix := int64(0), int64(0), int64(0)
	metricPrefix := fmt.Sprintf("%s.predictorfill.%s.cost_type.%d.ocpx_goal.%d", zae.Service(), ecpmCalExpFlag, bizItem.BidType, pandoraItem.IndexAd.GetOcpcGoal())
	switch {
	case bizItem.BidType == plutusModel.BidTypeCPM:
		ecpmScore = bizItem.BidPrice
		factBidPrice = ecpmScore / plutusModel.AdCpmBaseUnit
		factCtr = -1
	case bizItem.BidType == plutusModel.BidTypeOCPM:
		ecpmScore = bizItem.BidPrice
		if bizItem.OcpcStatus == plutusModel.OCPCStage2 {
			if pandoraItem.IndexAd.GetOcpcGoal() == int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT) {
				ecpmScore = e.computeOcpmDeepBidEcpm(pandoraItem)

				pandoraItem.EstimateCpmBid = ecpmScore
			} else {
				ecpmScore = e.computeOcpmStage2DefaultEcpm(pandoraItem)
			}
			if (ecpmScore == 0) && !plutusContext.IsEcpmCalExpEnabled(ecpmCalExpFlag) {

				ecpmScore = ocpmSecondBidFloor
				ecpmScoreZeroFix++
			}
		}
		factBidPrice = ecpmScore / plutusModel.AdCpmBaseUnit
		factCtr = -1
	case bizItem.BidType == plutusModel.BidTypeOCPC && bizItem.OcpcStatus == plutusModel.OCPCStage2:

		bid := auctionprice.OcpcMinBidPrice
		if pandoraItem.BudgetFactor.FinalBf > 0 {
			pandoraItem.EstimateBid *= float64(pandoraItem.BudgetFactor.FinalBf)
		}
		if estimateBid := pandoraItem.EstimateBid; estimateBid > 0 {
			bid = estimateBid
		}
		ecpmScore = bid * pandoraItem.Ctr * plutusModel.AdCpmBaseUnit
		factBidPrice = bid
		factCtr = pandoraItem.Ctr
	case bizItem.BidType == plutusModel.BidTypeCPC || (bizItem.BidType == plutusModel.BidTypeOCPC && bizItem.OcpcStatus == plutusModel.OCPCStage1):

		ecpmScore = bizItem.BidPrice * pandoraItem.Ctr * plutusModel.AdCpmBaseUnit
		factBidPrice = bizItem.BidPrice
		factCtr = pandoraItem.Ctr
	default:
		log.Errorf(ctx, "unsupported bidtype: %d   ocpcstatus: %d", bizItem.BidType, bizItem.OcpcStatus)
	}

	if ecpmScore == 0 {
		ecpmScoreZero++
	} else {
		ecpmScoreNotZero++
	}

	statsd.Count(fmt.Sprintf("%s.ecpm_score_zero_v2", metricPrefix), ecpmScoreZero)
	statsd.Count(fmt.Sprintf("%s.ecpm_score_not_zero_v2", metricPrefix), ecpmScoreNotZero)
	statsd.Count(fmt.Sprintf("%s.ecpm_score_fix_v2", metricPrefix), ecpmScoreZeroFix)
	return ecpmScore, factBidPrice, factCtr
}

func (e *ECPMCompute) computeOcpmStage2DefaultEcpm(pandoraItem *plutusItem.Item) float64 {
	if pandoraItem.BudgetFactor.FinalBf > 0 {
		pandoraItem.EstimateCpmBid *= float64(pandoraItem.BudgetFactor.FinalBf)
	}
	return pandoraItem.EstimateCpmBid
}

func (e *ECPMCompute) computeOcpmDeepBidEcpm(pandoraItem *plutusItem.Item) float64 {
	activateEcpm := pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.RankConvRate * plutusModel.AdCpmBaseUnit
	if pandoraItem.BudgetFactor.FinalBf > 0 {
		activateEcpm *= float64(pandoraItem.BudgetFactor.FinalBf)
	}
	switch pandoraItem.IndexAd.GetDeepConversionStatus() {
	case plutusModel.DeepConversionStatus1:
		pandoraItem.OcpxShallowEcpm = activateEcpm
		return activateEcpm
	case plutusModel.DeepConversionStatus2:
		alpha := e.calcOcpmDeepConversionAlpha(pandoraItem.IndexAd.GetDeepConversionQualifiedDays())
		paymentEcpm := e.calcPaymentOcpmEcpm(pandoraItem.IndexAd, pandoraItem)
		pandoraItem.OcpxAlphaWeight = alpha
		pandoraItem.OcpxDeepEcpm = paymentEcpm
		pandoraItem.OcpxShallowEcpm = activateEcpm
		ecpm := (1-alpha)*activateEcpm + alpha*paymentEcpm
		return ecpm
	case plutusModel.DeepConversionStatus3:
		paymentEcpm := e.calcPaymentOcpmEcpm(pandoraItem.IndexAd, pandoraItem)
		pandoraItem.OcpxDeepEcpm = paymentEcpm
		return paymentEcpm
	}
	return 0
}

func (e *ECPMCompute) calcPaymentOcpmEcpm(indexAd *plutus_adindex_thrift.Ad, pandoraItem *plutusItem.Item) float64 {
	ecpm := indexAd.GetDeepConversionPrice() * pandoraItem.RankConvRate * pandoraItem.RankDCVR * plutusModel.AdCpmBaseUnit
	if pandoraItem.BudgetFactor.FinalDeepBf2 > 0 {
		ecpm *= float64(pandoraItem.BudgetFactor.FinalDeepBf2)
	}
	return ecpm
}

func (e *ECPMCompute) calcOcpmDeepConversionAlpha(qualifiedDays int64) float64 {
	return math.Min(0.3+0.1*float64(qualifiedDays), 1)
}
