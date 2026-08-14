package crowdfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/mapslice"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type OrientationCrowdFilter struct {
	*filter.TelemetryFilter
}

func NewOrientationCrowdFilter(name string, config map[string]string) *OrientationCrowdFilter {
	f := &OrientationCrowdFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *OrientationCrowdFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *OrientationCrowdFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	userCrowds := user.GetBizUser().Crowds

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		orientationCrowd := bizItem.Promotion.Targeting.OrientationCrowd

		if len(orientationCrowd) == 0 {
			results = append(results, item)
			continue
		}

		bizItem.GetBusiness().MatchCrowds = mapslice.Intersect(userCrowds, orientationCrowd)

		if len(bizItem.GetBusiness().MatchCrowds) == 0 {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
