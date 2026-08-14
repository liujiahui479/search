package agefilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type AgeFilter struct {
	*filter.TelemetryFilter
}

func NewAgeFilter(name string, config map[string]string) *AgeFilter {
	f := &AgeFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *AgeFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *AgeFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	age := user.GetBizUser().Age

	for _, item := range items {
		promotion := zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion

		ageMap := promotion.Targeting.AgeMap

		if len(ageMap) == 0 {
			results = append(results, item)
			continue
		}

		if _, ok := ageMap[age]; ok {
			results = append(results, item)
		}
	}

	return results, nil
}
