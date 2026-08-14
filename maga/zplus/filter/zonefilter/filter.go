package zonefilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ZoneFilter struct {
	*filter.TelemetryFilter
}

func NewZoneFilter(name string, config map[string]string) *ZoneFilter {
	f := &ZoneFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ZoneFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ZoneFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	zoneID := requestCtx.GetBizContext().ZoneID

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		promotion := bizItem.Promotion

		if _, ok := promotion.ZoneIDMap[zoneID]; !ok {
			continue
		}

		if bid, ok := promotion.BidFactors[zoneID]; ok {
			if bid.Valid == 0 {
				continue
			}
		}

		results = append(results, item)
	}

	return results, nil
}
