package genderfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type GenderFilter struct {
	*filter.TelemetryFilter
}

func NewGenderFilter(name string, config map[string]string) *GenderFilter {
	f := &GenderFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *GenderFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *GenderFilter) Filter(
	ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	gender := int64(user.GetBizUser().Gender)

	results := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		promotion := zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion

		genderMap := promotion.Targeting.GenderMap

		if len(genderMap) == 0 {
			results = append(results, item)
			continue
		}

		if _, ok := genderMap[gender]; !ok {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
