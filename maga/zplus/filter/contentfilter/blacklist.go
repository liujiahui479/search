package contentfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type BlacklistFilter struct {
	*filter.TelemetryFilter

	excludeContent map[string]struct{}
}

func NewBlacklistFilter(name string, config map[string]string, excludeContent map[string]struct{}) *BlacklistFilter {
	f := &BlacklistFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		excludeContent:  excludeContent,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *BlacklistFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *BlacklistFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		val := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if _, ok := f.excludeContent[val.Creative.Content]; ok {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}
