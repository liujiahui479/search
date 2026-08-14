package predictor

import (
	"context"
	"slices"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/dream"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/requestmodel"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	businessSignQuickApp           = "quickapp"
	businessSignQuickAppCold       = "quickapp_cold"
	businessSignOCPMOCPX           = "ocpm_deep"
	businessSignTuneup             = "app_tune_up"
	businessSignLeagueNotGame      = "league_not_game"
	businessSignLeagueActivateOCpm = "league_activate_ocpm"

	CalibrationSignTogether            = "together"
	CalibrationSignSeparate            = "separate"
	CalibrationSignDoublePriceTogether = "double_price_together"
)

type PredictSignLogic struct{}

func (p *PredictSignLogic) Load(ctx context.Context, name string, config map[string]string) error {
	return nil
}

func (p *PredictSignLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	last3TimeUnix := time.Now().AddDate(0, 0, -3).Unix()
	quickAppItemCount := 0
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if !dream.NeedPredict(item) {

			plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			continue
		}

		if p.isQuickApp(requestCtx, item) {
			pandoraItem.CalibrationSign = CalibrationSignSeparate
			quickAppItemCount++
			if !requestmodel.IsFlowRequestModel(requestCtx) {
				pandoraItem.BusinessSign = businessSignQuickAppCold
			} else if !requestmodel.IsCreativeRequestModel(item, last3TimeUnix) {
				pandoraItem.BusinessSign = businessSignQuickAppCold
			} else {
				pandoraItem.BusinessSign = businessSignQuickApp
			}
		} else if p.isOcpmOcpx(requestCtx, item) {
			pandoraItem.CalibrationSign = CalibrationSignDoublePriceTogether
			pandoraItem.BusinessSign = businessSignOCPMOCPX
		} else if p.isTuneup(requestCtx, item) {
			pandoraItem.CalibrationSign = CalibrationSignSeparate
			pandoraItem.BusinessSign = businessSignTuneup
		} else if p.isLeagueActivateOCpm(requestCtx, item) {
			pandoraItem.CalibrationSign = CalibrationSignTogether
			pandoraItem.BusinessSign = businessSignLeagueActivateOCpm
		}

	}
	requestmodel.LogQuickAppItemNum(quickAppItemCount, requestCtx, "rank")
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneNuwa:
		p.signDeliver(requestCtx)
	}
	return nil
}

func (p *PredictSignLogic) signDeliver(requestCtx *model.FrameRequestContext) {
	for _, item := range plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsPredeliver {
		plutusItem.PlutusItem(item.GetBizItem().Pandora).BusinessSign = businessSignOCPMOCPX
	}
}

func (p *PredictSignLogic) isLeagueActivateOCpm(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
	return requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && pandoraItem.IndexAd.GetBidType() == plutusModel.BidTypeOCPM && ocpxGoal == int64(biddingDao.OcpxGoalEnum_ACTIVATE) && requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_zy_install_ocpm"] == "1"
}

func (p *PredictSignLogic) isTuneup(_ *model.FrameRequestContext, item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
	targetType := pandoraItem.IndexAd.GetTargetType()
	costType := pandoraItem.IndexAd.GetBidType()
	return (ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP)) || (targetType == creativedb.TargetTypeDeeplink && costType == plutusModel.BidTypeCPC)
}

func (p *PredictSignLogic) isLeagueNotGame(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	return (requestCtx.GetBizContext().ChannelID != channelEffectGame) && requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && !slices.Contains(defaultGameIndustryIDs, pandoraItem.IndexAd.GetIndustryID())
}

func (p *PredictSignLogic) isOcpmOcpx(_ *model.FrameRequestContext, item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
	return pandoraItem.IndexAd.GetBidType() == plutusModel.BidTypeOCPM && item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 && ocpxGoal == int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT)
}

func (p *PredictSignLogic) isQuickApp(_ *model.FrameRequestContext, item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
	targetType := pandoraItem.IndexAd.GetTargetType()
	costType := pandoraItem.IndexAd.GetBidType()
	return (ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP)) || (targetType == creativedb.TargetTypeQuickApp && costType == plutusModel.BidTypeCPC)
}
