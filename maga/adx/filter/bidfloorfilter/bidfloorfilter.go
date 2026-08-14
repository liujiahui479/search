package bidfloorfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: filter
type BidFloorFilter struct {
	*filter.TelemetryFilter
}

func (b *BidFloorFilter) InitLogic(name string, config map[string]string) (any, error) {
	b.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	b.TelemetryFilterFunc = b.Filter
	return b, nil
}

func (b *BidFloorFilter) Filter(_ context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	modelCtx := reqCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	if adxCtx.AdxAdZone == nil {
		return items, nil
	}
	zoneBidFloor := adxCtx.AdxAdZone.GetBidFloorPrice(modelCtx.PlatformType)
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !adxIt.IsFilter() {
			continue
		}
		if adxIt.SaleType != adxorder.SaleTypeRTB {
			continue
		}
		bidFloor := zoneBidFloor
		if adxIt.OrderBidfloor > 0 {
			bidFloor = adxIt.OrderBidfloor
		}
		if adxIt.BidPrice == nil || typeconv.ToValue(adxIt.BidPrice) < bidFloor {
			adxIt.Reason = adxItem.ThirdRTBBidFloor
		}
	}
	return items, nil
}
