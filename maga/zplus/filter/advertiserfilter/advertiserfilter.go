package advertiserfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type AdvertiserFilter struct {
	*filter.TelemetryFilter

	Advertisers []int64 `inject:"AdvertiserBlacklist"`
}

func NewAdvertiserFilter(name string, config map[string]string, advertisers []int64) *AdvertiserFilter {
	slices.Sort(advertisers)
	f := &AdvertiserFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		Advertisers:     advertisers,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *AdvertiserFilter) InitLogic(name string, config map[string]string) (any, error) {
	slices.Sort(f.Advertisers)
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *AdvertiserFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {

		if _, ok := slices.BinarySearch(f.Advertisers, zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion.AdvertiserID); ok {
			continue
		}
		results = append(results, item)
	}

	return results, nil
}
