package validfilter

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ValidFilter struct {
	*filter.TelemetryFilter
}

func NewValidFilter(name string, config map[string]string) *ValidFilter {
	f := &ValidFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ValidFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ValidFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))
	now := time.Now().Unix()

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil || bizItem.Promotion == nil {
			continue
		}

		promotion := bizItem.Promotion
		if promotion.StartTime > now {
			continue
		}
		if promotion.EndTime != 0 && promotion.EndTime <= now {
			continue
		}
		results = append(results, item)
	}

	return results, nil
}
