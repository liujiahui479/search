package adflowfilter

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: filter
type AdFlowFilter struct {
	*filter.TelemetryFilter
}

func (a *AdFlowFilter) InitLogic(name string, config map[string]string) (any, error) {
	a.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	a.TelemetryFilterFunc = a.Filter
	return a, nil
}

func (a *AdFlowFilter) Filter(_ context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	modelCtx := reqCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if adxCtx.IsTestUser {
		return items, nil
	}
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.Reason != adxItem.Ok {
			continue
		}
		if a.isOnlyZplus(reqCtx, typeconv.ToValue(adxIt.Type)) {
			adxIt.Reason = adxItem.AdFlowFilter
			continue
		}
		if !a.removeInternalAd(reqCtx, adxIt) {
			adxIt.Reason = adxItem.AdFlowInternalAdFilter
			continue
		}
	}
	return items, nil
}

func (a *AdFlowFilter) isOnlyZplus(reqCtx *model.FrameRequestContext, adType int64) bool {
	experiments := reqCtx.GetCommonContext().AbMap()
	if len(experiments) == 0 || experiments[adxModel.CAdFlow] != "5" {
		return false
	}
	reqContext := reqCtx.GetBizContext()
	isOnlyZplus := reqContext.ZoneID == int64(adzone.AdZoneID_ADZONE_APP_FEED) || reqContext.Location == "app_feed_follow"
	if !isOnlyZplus {
		return false
	}
	return adType == adxItem.AdTypeAd
}

func (a *AdFlowFilter) removeInternalAd(reqCtx *model.FrameRequestContext, res *adxItem.Item) bool {
	experiments := reqCtx.GetCommonContext().AbMap()
	if len(experiments) == 0 || experiments[adxModel.CAdFlow] != "7" {
		return true
	}
	if res.NewAd == nil {
		return false
	}
	if a.checkInternalAd(res.NewAd) && len(res.NewAd.GetAdsV2()) > 0 {
		return false
	}
	return true
}

func (a *AdFlowFilter) checkInternalAd(ad *assigner_engine_thrift.Ad2) bool {
	if ad.GetCategory() == 2 {
		return true
	}
	if ad.GetBusinessUnit() == assigner_engine_thrift.BusinessUnit_Brand && ad.GetType() == adxItem.AdTypeContent {
		return true
	}
	if ad.GetBusinessUnit() == assigner_engine_thrift.BusinessUnit_Content {
		return true
	}
	return false
}
