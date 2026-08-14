package osfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type OsFilter struct {
	*filter.TelemetryFilter
}

func NewOsFilter(name string, config map[string]string) *OsFilter {
	f := &OsFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *OsFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *OsFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	deviceOS := user.GetBizUser().DeviceInfo.PlatformOS

	for _, item := range items {
		promotion := zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion

		osMap := promotion.Targeting.OSMap

		if len(osMap) == 0 {
			results = append(results, item)
			continue
		}

		if _, ok := osMap[deviceOS]; !ok {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
