package adquantityfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const nextAdCount = 151

// @TYPE: filter
type AdQuantityFilter struct {
	*filter.TelemetryFilter
}

func (a *AdQuantityFilter) InitLogic(name string, config map[string]string) (any, error) {
	a.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	a.TelemetryFilterFunc = a.Filter
	return a, nil
}

func (a *AdQuantityFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) (result []*model.FrameItem, err error) {
	bizContext := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if len(items) > 0 {
		adxCtx.AppendItems(items)
	}
	if adxCtx.IsPreview {
		if len(adxCtx.Items) > 0 {
			adxCtx.IsAdQuantity = true
			return
		}
		adxCtx.IsPreview = false
	}
	if adxModel.IsNext(bizContext.ZoneID) {
		adxCtx.IsAdQuantity = len(adxCtx.Items) == nextAdCount
		return
	}
	if len(bizContext.AdSlotPositions) == 0 {
		adxCtx.IsAdQuantity = len(adxCtx.Items) > 0
		return
	}
	adxCtx.IsAdQuantity = len(adxCtx.Items) >= len(bizContext.AdSlotPositions)
	return
}
