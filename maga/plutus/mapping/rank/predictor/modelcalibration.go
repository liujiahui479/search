package predictor

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/dream"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/requestmodel"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

type ModelCalibrationLogic struct{}

func (p *ModelCalibrationLogic) Load(ctx context.Context, name string, config map[string]string) error {
	return nil
}

func (p *ModelCalibrationLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	ctrRequestPcoc := p.calculateRequestCtrPcoc(requestCtx)
	convThreshold, minBf, maxBf, smoothConversion := p.getCvrPcocConfig(requestCtx)
	ecpmCalExpFlag := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.EcpmExpFlag

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		targetType := pandoraItem.IndexAd.GetTargetType()
		ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
		ctrPcoc := float32(1.0)
		cvrPcoc := float32(1.0)
		ctcvrPcoc := float32(1.0)
		if !dream.NeedPredict(item) {

			continue
		}
		isQuickAppOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP) || (targetType == creativedb.TargetTypeQuickApp && pandoraItem.IndexAd.BidType == plutusModel.BidTypeCPC)
		isTuneUpOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP) || (targetType == creativedb.TargetTypeDeeplink && pandoraItem.IndexAd.BidType == plutusModel.BidTypeCPC)

		if ((isQuickAppOcpx || isTuneUpOcpx) && ecpmCalExpFlag != "2") || (ecpmCalExpFlag == "2" && pandoraItem.CalibrationSign == CalibrationSignSeparate) {

			ctrPcoc1 := ctrRequestPcoc
			ctrPcoc2 := float32(1.0)
			if !isQuickAppOcpx {

				ctrPcoc1 = 1.0
				ctrPcoc2 = p.calculateCtrPcoc(ctx, requestCtx, item)
			}

			ctrPcoc = ctrPcoc1 * ctrPcoc2
			p.postDealWithCtr(requestCtx, item, ctrPcoc)
			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver.quick_model.user.%d.ctr", item.GetBizItem().UserID), pandoraItem.Ctr*text.N100W)

			cvrPcoc = p.calculateCvrPcoc(ctx, requestCtx, item, convThreshold, minBf, maxBf, smoothConversion)

			p.postDealWithCvr(requestCtx, item, cvrPcoc)

		} else if (pandoraItem.IndexAd.GetOcpcGoal() == int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT) && pandoraItem.IndexAd.BidType == plutusModel.BidTypeOCPM && ecpmCalExpFlag != "2") || (ecpmCalExpFlag == "2" && pandoraItem.CalibrationSign == CalibrationSignDoublePriceTogether) {

			pandoraItem.RankConvRate = pandoraItem.ModelConvRate
			pandoraItem.RankDCVR = pandoraItem.ModelDCVR
			if ecpmCalExpFlag == "2" && pandoraItem.CalibrationSign == CalibrationSignDoublePriceTogether {
				ctcvrPcoc = p.calculateCtcvrPcoc(ctx, requestCtx, item)
				p.postDealWithCtcvr(requestCtx, item, ctcvrPcoc)
			}
		} else if ecpmCalExpFlag == "2" && pandoraItem.CalibrationSign == CalibrationSignTogether {
			ctcvrPcoc = p.calculateCtcvrPcoc(ctx, requestCtx, item)
			p.postDealWithCtcvr(requestCtx, item, ctcvrPcoc)
		} else {

			if ecpmCalExpFlag == "1" {
				pandoraItem.Ctr = pandoraItem.ModelCTR
				pandoraItem.RankCVR = pandoraItem.ModelCVR
				pandoraItem.RankConvRate = pandoraItem.ModelConvRate
				pandoraItem.RankDCVR = pandoraItem.ModelDCVR
			} else if ecpmCalExpFlag == "2" {
				isOcpm := pandoraItem.IndexAd.GetBidType() == plutusModel.BidTypeOCPM
				isOcpc := pandoraItem.IndexAd.GetBidType() == plutusModel.BidTypeOCPC
				isCpc := pandoraItem.IndexAd.GetBidType() == plutusModel.BidTypeCPC
				if isOcpm {
					ctcvrPcoc = p.calculateCtcvrPcoc(ctx, requestCtx, item)
					p.postDealWithCtcvr(requestCtx, item, ctcvrPcoc)
				} else if isOcpc || isCpc {
					ctrPcoc := p.calculateCtrPcoc(ctx, requestCtx, item)
					p.postDealWithCtr(requestCtx, item, ctrPcoc)
					if isOcpc {
						cvrPcoc = p.calculateCvrPcoc(ctx, requestCtx, item, convThreshold, minBf, maxBf, smoothConversion)
						p.postDealWithCvr(requestCtx, item, cvrPcoc)
					} else {
						pandoraItem.RankCVR = pandoraItem.ModelCVR
					}
				}
			}
		}

		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver.quick_model.user.%d.cvr", item.GetBizItem().UserID), pandoraItem.RankCVR*text.N100W)
	}

	return nil
}

func (p *ModelCalibrationLogic) postDealWithCtcvr(requestCtx *model.FrameRequestContext, item *model.FrameItem, pcoc float32) {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	if pcoc <= 0 {
		pcoc = 1.0
	}

	minPcoc := float32(0.02)
	maxPcoc := 1 / minPcoc
	pcoc = min(max(pcoc, minPcoc), maxPcoc)

	ctcvr := min(pandoraItem.ModelConvRate/float64(pcoc), 1.0)
	pandoraItem.RankConvRate = ctcvr
}

func (p *ModelCalibrationLogic) postDealWithCtr(requestCtx *model.FrameRequestContext, item *model.FrameItem, pcoc float32) {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	if pcoc <= 0 {
		pcoc = 1.0
	}

	minPcoc, maxPcoc := p.minMaxPcoc(requestCtx, item)
	pcoc = min(max(pcoc, minPcoc), maxPcoc)

	ctr := min(pandoraItem.ModelCTR/float64(pcoc), 1.0)
	pandoraItem.Ctr = ctr
}

func (p *ModelCalibrationLogic) postDealWithCvr(requestCtx *model.FrameRequestContext, item *model.FrameItem, pcoc float32) {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	if pcoc <= 0 {
		pcoc = 1.0
	}

	minPcoc, maxPcoc := p.minMaxPcoc(requestCtx, item)
	pcoc = min(max(pcoc, minPcoc), maxPcoc)

	cvr := min(pandoraItem.ModelCVR/float64(pcoc), 1.0)
	pandoraItem.RankCVR = cvr
}

func (p *ModelCalibrationLogic) minMaxPcoc(requestCtx *model.FrameRequestContext, item *model.FrameItem) (float32, float32) {
	minPcoc := float32(0.1)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_min", "0.1"), 32); err == nil {
		minPcoc = float32(value)
	}
	maxPcoc := float32(10.0)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_max", "10.0"), 32); err == nil {
		maxPcoc = float32(value)
	}
	if !requestmodel.IsFlowRequestModel(requestCtx) || !requestmodel.IsCreativeRequestModel(item, time.Now().AddDate(0, 0, -3).Unix()) {
		newRequestOrItemMaxPcoc := float32(20.0)
		if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_new_pcoc_max", "20.0"), 32); err == nil {
			newRequestOrItemMaxPcoc = float32(value)
		}
		maxPcoc = newRequestOrItemMaxPcoc
	}
	return minPcoc, maxPcoc
}

func (p *ModelCalibrationLogic) calculateRequestCtrPcoc(requestCtx *model.FrameRequestContext) float32 {
	ctxFeature := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	expID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID
	threhold := int64(config.GetIntByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_click_threshold", 20))

	pcoc := float32(1.0)
	hourPcoc := float32(1.0)
	dayPcoc := float32(1.0)
	dayFinalPcoc := float32(1.0)
	wholeDayFinalPcoc := float32(1.0)

	if ctxFeature.ThirdZoneIDBundleIDHourClick > 0 {
		hourPcoc = ctxFeature.ThirdZoneIDBundleIDHourModelPctrSum / float32(ctxFeature.ThirdZoneIDBundleIDHourClick)
	}
	if ctxFeature.ThirdZoneIDBundleIDDayClick > 0 {
		dayPcoc = ctxFeature.ThirdZoneIDBundleIDDayModelPctrSum / float32(ctxFeature.ThirdZoneIDBundleIDDayClick)
	}
	if ctxFeature.ThirdZoneIDBundleIDDayClick > 0 {
		dayFinalPcoc = ctxFeature.ThirdZoneIDBundleIDDayPctrSum / float32(ctxFeature.ThirdZoneIDBundleIDDayClick)
	}
	if ctxFeature.WholeDayClick > 0 {
		wholeDayFinalPcoc = ctxFeature.WholeDayPctrSum / float32(ctxFeature.WholeDayClick)
	}

	if ctxFeature.ThirdZoneIDBundleIDDayClick < threhold {

		pcoc = 1.0
	} else if dayFinalPcoc > 1.0 {

		if ctxFeature.ThirdZoneIDBundleIDHourClick >= threhold {
			pcoc = max(hourPcoc, dayPcoc)
		} else {
			pcoc = dayPcoc
		}
	} else if dayFinalPcoc < 1.0 {

		if ctxFeature.ThirdZoneIDBundleIDHourClick >= threhold {
			pcoc = min(hourPcoc, dayPcoc)
		} else {
			pcoc = dayPcoc
		}
	}

	if wholeDayFinalPcoc > 1.0 {

		pcoc = pcoc * wholeDayFinalPcoc
	}

	metricPackageName := requestmodel.MetricFrom(requestCtx.GetBizContext().BundleID, "empty_package_name")
	metricThirdZoneID := requestmodel.MetricFrom(requestCtx.GetBizContext().ThirdZoneID, "empty_third_zone_id")
	metricExpID := requestmodel.MetricFrom(expID, "empty_exp_id")

	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.quickapp_model.pcoc.%s.%s.%s", metricExpID, metricThirdZoneID, metricPackageName), float64(pcoc))
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.quickapp_model.hourpcoc.%s.%s.%s", metricExpID, metricThirdZoneID, metricPackageName), float64(hourPcoc))
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.quickapp_model.daypcoc.%s.%s.%s", metricExpID, metricThirdZoneID, metricPackageName), float64(dayPcoc))

	return pcoc
}

func (p *ModelCalibrationLogic) getCvrPcocConfig(requestCtx *model.FrameRequestContext) (int64, float32, float32, float32) {
	convThreshold := int64(config.GetIntByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_cvr_pcoc_hour_threshold", 9))
	minBf := float32(0.56)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_min_cmst_bf", "0.56"), 32); err == nil {
		minBf = float32(value)
	}
	maxBf := float32(1.76)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_max_cmst_bf", "1.76"), 32); err == nil {
		maxBf = float32(value)
	}
	smoothConversion := float32(9)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_conv_smooth_conversion", "9"), 32); err == nil && value > 0 {
		smoothConversion = float32(value)
	}
	return convThreshold, minBf, maxBf, smoothConversion
}

func (p *ModelCalibrationLogic) calculateCtcvrPcoc(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) float32 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	pcoc := float32(1)
	dayModelPcoc := float32(1)
	dayRankPcoc := float32(1)
	hourModelPcoc := float32(1)
	hourRankPcoc := float32(1)
	smooth := int64(10)
	minpcoc := float32(0.55)
	maxpcoc := float32(1 / minpcoc)

	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion > 0 {

		dayModelPcoc = float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayModelPctcvrSum) / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion)
		dayRankPcoc = float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayPctcvrSum) / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion)

		if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion < smooth {
			weight := float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion) / float32(smooth)
			dayModelPcoc = 1*(1-weight) + dayModelPcoc*weight
			dayRankPcoc = 1*(1-weight) + dayRankPcoc*weight
		}
	}

	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion > 0 {

		hourModelPcoc = float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourModelPctcvrSum) / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion)
		hourRankPcoc = float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourPctcvrSum) / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion)

		if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion < smooth {
			weight := float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion) / float32(smooth)
			hourModelPcoc = 1*(1-weight) + hourModelPcoc*weight
			hourRankPcoc = 1*(1-weight) + hourRankPcoc*weight
		}
	} else {
		hourModelPcoc = dayModelPcoc
		hourRankPcoc = dayRankPcoc
	}

	if dayRankPcoc < minpcoc {

		pcoc = min(dayRankPcoc, dayModelPcoc, hourModelPcoc, hourRankPcoc)
	} else if dayRankPcoc > maxpcoc {

		pcoc = max(dayRankPcoc, dayModelPcoc, hourModelPcoc, hourRankPcoc)
	}

	return pcoc
}

func (p *ModelCalibrationLogic) calculateCtrPcoc(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) float32 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	pcoc := float32(1)
	dayModelPcoc := float32(1)
	dayRankPcoc := float32(1)
	hourModelPcoc := float32(1)
	hourRankPcoc := float32(1)
	smoothClick := int64(20)
	minpcoc := float32(0.7)
	maxpcoc := float32(1 / 0.7)

	if pandoraItem.CtrPcocStat.DayClick > 0 {
		dayModelPcoc = float32(pandoraItem.CtrPcocStat.DayModelPctrSum) / float32(pandoraItem.CtrPcocStat.DayClick)
		dayRankPcoc = float32(pandoraItem.CtrPcocStat.DayPctrSum) / float32(pandoraItem.CtrPcocStat.DayClick)

		if pandoraItem.CtrPcocStat.DayClick < smoothClick {
			weight := float32(pandoraItem.CtrPcocStat.DayClick) / float32(smoothClick)
			dayModelPcoc = 1*(1-weight) + dayModelPcoc*weight
			dayRankPcoc = 1*(1-weight) + dayRankPcoc*weight
		}
	}

	if pandoraItem.CtrPcocStat.HourClick > 0 {

		hourModelPcoc = float32(pandoraItem.CtrPcocStat.HourModelPctrSum) / float32(pandoraItem.CtrPcocStat.HourClick)
		hourRankPcoc = float32(pandoraItem.CtrPcocStat.HourPctrSum) / float32(pandoraItem.CtrPcocStat.HourClick)

		if pandoraItem.CtrPcocStat.HourClick < smoothClick {
			weight := float32(pandoraItem.CtrPcocStat.HourClick) / float32(smoothClick)
			hourModelPcoc = 1*(1-weight) + hourModelPcoc*weight
			hourRankPcoc = 1*(1-weight) + hourRankPcoc*weight
		}
	} else {
		dayModelPcoc = dayModelPcoc
		dayRankPcoc = dayRankPcoc
	}

	if dayRankPcoc < minpcoc {

		pcoc = min(dayRankPcoc, dayModelPcoc, hourModelPcoc, hourRankPcoc)
	} else if dayRankPcoc > maxpcoc {

		pcoc = max(dayRankPcoc, dayModelPcoc, hourModelPcoc, hourRankPcoc)
	}

	return pcoc
}

func (p *ModelCalibrationLogic) calculateCvrPcoc(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, convThreshold int64, minBf float32, maxBf float32, smoothConversion float32) float32 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	adID := item.GetBizItem().AdID

	pcoc := float32(1)
	dayModelPcoc := float32(1)
	dayRankPcoc := float32(1)
	hourModelPcoc := float32(1)
	hourModelPcocRaw := float32(1)
	hourRankPcoc := float32(1)
	hourRankPcocRaw := float32(1)

	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion > 0 {
		dayModelPcoc = pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayModelPcvrSum / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion)
		dayRankPcoc = pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayPcvrSum / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion)
	}

	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion > 0 {

		hourModelPcocRaw = pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourModelPcvrSum / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion)
		hourRankPcocRaw = pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourPcvrSum / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion)
	}

	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion > 0 && smoothConversion > 0 {

		weight := float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion) / (float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion) + smoothConversion*2)
		hourModelPcoc = 1*(1-weight) + hourModelPcocRaw*weight
		hourRankPcoc = 1*(1-weight) + hourRankPcocRaw*weight
	} else {
		hourModelPcoc = dayModelPcoc
		hourRankPcoc = dayRankPcoc
	}

	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion <= 0 {

		pcoc = 1.0
	} else {

		if dayRankPcoc < minBf {

			pcoc = min(dayRankPcoc, dayModelPcoc, hourModelPcoc, hourRankPcoc)
		} else if dayRankPcoc > maxBf {

			pcoc = max(dayRankPcoc, dayModelPcoc, hourModelPcoc, hourRankPcoc)
		}

		weight := float32(1)
		if smoothConversion > 0 {
			weight = float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion) / (float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion) + smoothConversion)
			pcoc = p.smoothPcoc(pcoc, weight)
		}
	}

	if float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayView) > smoothConversion*40 {
		metricPackageName := requestmodel.MetricFrom(requestCtx.GetBizContext().BundleID, "empty_package_name")
		metricThirdZoneID := requestmodel.MetricFrom(requestCtx.GetBizContext().ThirdZoneID, "empty_third_zone_id")
		metricExpID := requestmodel.MetricFrom(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CvrPcocCalibationExpID, "empty_exp_id")
		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.quickapp_model.pcoc_cvr.%s.%s.%s.%d", metricExpID, metricThirdZoneID, metricPackageName, adID), float64(pcoc))
		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.quickapp_model.daypcoc_cvr.%s.%s.%s.%d", metricExpID, metricThirdZoneID, metricPackageName, adID), float64(dayRankPcoc))
	}

	return pcoc
}

func (p *ModelCalibrationLogic) calculateConversion2GmvPcoc(ctx context.Context, requestCtx *model.FrameRequestContext, minGmvPcoc float32, maxGmvPcoc float32, enableConversion2GmvPcoc bool, conversion2GmvBeta float32, item *model.FrameItem) float32 {
	return 1.0
}

func (p *ModelCalibrationLogic) betaPosteriorMean(observationCount float32, beta float32) float32 {
	if observationCount <= 0 {
		return 0
	}
	if beta <= 0 {
		beta = 9.0
	}

	return (1 + observationCount) / (1 + beta + observationCount)
}

func (p *ModelCalibrationLogic) smoothPcoc(pcoc float32, weight float32) float32 {
	if pcoc <= 0 {
		return 1
	}
	pcocBf := float32(1) / pcoc
	pcocBf = 1*(1-weight) + pcocBf*weight
	return float32(1) / pcocBf
}
