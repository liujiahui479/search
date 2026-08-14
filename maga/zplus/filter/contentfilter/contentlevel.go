package contentfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ContentLevelFilter struct {
	*filter.TelemetryFilter

	FilterLevels []string `inject:"filterLevels"`
}

func NewContentLevelFilter(name string, config map[string]string, filterLevels []string) *ContentLevelFilter {
	f := &ContentLevelFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		FilterLevels:    filterLevels,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ContentLevelFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ContentLevelFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		if slices.Contains(f.FilterLevels, bizItem.Content.GetLevel()) {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
