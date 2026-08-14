package crowdfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/mapslice"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ExcludeCrowdFilter struct {
	*filter.TelemetryFilter
}

func NewExcludeCrowdFilter(name string, config map[string]string) *ExcludeCrowdFilter {
	f := &ExcludeCrowdFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ExcludeCrowdFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ExcludeCrowdFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	userCrowds := user.GetBizUser().Crowds

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		excludeCrowd := bizItem.Promotion.Targeting.ExcludeCrowd

		if len(excludeCrowd) == 0 {
			results = append(results, item)
			continue
		}

		if mapslice.ContainsOne(userCrowds, excludeCrowd) {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
