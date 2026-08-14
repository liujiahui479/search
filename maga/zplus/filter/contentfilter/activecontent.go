package contentfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/utils"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	recallCountStatsdTpl    = "zplus_search.recall.xg.search.count.all.count"
	creativeRecallStatsdTpl = "zplus_search.recall.xg.10001.%d.content.%d.count"
)

type ActiveContentFilter struct {
	*filter.TelemetryFilter
}

func NewActiveContentFilter(name string, config map[string]string) *ActiveContentFilter {
	f := &ActiveContentFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ActiveContentFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ActiveContentFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	creativeIDs := make([]int64, 0, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if bizItem == nil {
			continue
		}
		if bizItem.Creative == nil {
			continue
		}
		if bizItem.Promotion == nil {
			continue
		}
		result = append(result, item)
		creativeIDs = append(creativeIDs, item.GetBizItem().CreativeID)
	}

	utils.SafelyGo(func() {

		statsd.Count(recallCountStatsdTpl, int64(len(creativeIDs)))
		for _, id := range creativeIDs {
			statsd.Count(fmt.Sprintf(creativeRecallStatsdTpl, user.GetBizUser().DeviceInfo.PlatformOS, id), 1)
		}
	}, func(err error) {
	})

	return result, nil
}
