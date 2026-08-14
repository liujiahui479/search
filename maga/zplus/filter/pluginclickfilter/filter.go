package pluginclickfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type PluginClickFilter struct {
	*filter.TelemetryFilter

	advertisers []int64
}

func NewPluginClickFilter(name string, config map[string]string, advertisers []int64) *PluginClickFilter {
	f := &PluginClickFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		advertisers:     advertisers,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *PluginClickFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *PluginClickFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(f.advertisers) == 0 {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))

	clickedAdvertisers := zplusUser.ZplusUser2(user.GetBizUser().Pandora).HistoryData.ClickedAdvertisers

	if len(clickedAdvertisers) == 0 {
		return items, nil
	}

	for _, item := range items {

		if !slices.Contains(f.advertisers, item.GetBizItem().UserID) {
			results = append(results, item)
			continue
		}

		if slices.Contains(clickedAdvertisers, item.GetBizItem().UserID) {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
