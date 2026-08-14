package timefilter

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type PromotionRangeFilter struct {
	*filter.TelemetryFilter
}

func NewPromotionRangeFilter(name string, config map[string]string) *PromotionRangeFilter {
	f := &PromotionRangeFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *PromotionRangeFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *PromotionRangeFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	now := time.Now().Unix()

	for _, item := range items {
		pt := zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion

		if now < pt.StartTime {
			continue
		}

		if pt.EndTime != 0 && now > pt.EndTime {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
