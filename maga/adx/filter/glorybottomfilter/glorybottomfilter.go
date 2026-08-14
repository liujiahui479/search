package glorybottomfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: filter
type GloryBottomFilter struct {
	*filter.TelemetryFilter
}

func (g *GloryBottomFilter) InitLogic(name string, config map[string]string) (any, error) {
	g.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	g.TelemetryFilterFunc = g.Filter
	return g, nil
}

func (g *GloryBottomFilter) Filter(_ context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	adxCtx := adxContext.AdxContext(reqCtx.GetBizContext().Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	var isDeliverPDB bool
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.Reason != adxItem.Ok {
			continue
		}
		if adxIt.IsGloryPDB() {
			isDeliverPDB = true
			break
		}
	}
	if !isDeliverPDB {
		return items, nil
	}
	return g.filterGloryBottom(items)
}

func (g *GloryBottomFilter) filterGloryBottom(items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.PartyID == adxItem.PartyIDGlory {
			adxIt.Reason = adxItem.GloryBottom
		}
	}
	return items, nil
}
