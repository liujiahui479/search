package endfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"

	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type EndFilter struct {
	*filter.TelemetryFilter
}

func NewEndFilter(name string, config map[string]string) *EndFilter {
	filter := &EndFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	filter.TelemetryFilterFunc = filter.Filter
	return filter
}

func (f *EndFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *EndFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	recallTypeCounts := make(map[zplusItem.RecallType]int)

	for _, item := range items {
		recallType := zplusItem.RecallType(item.GetCommonItem().RecallIndex())
		recallTypeCounts[recallType] += 1
	}

	statsd.Count("zplus-engine.retrieval.mergefilter_request", 1)

	if len(items) == 0 {
		statsd.Count("zplus-engine.retrieval.mergefilter_zero", 1)
	}

	statsd.Gauge("zplus-engine.retrieval.mergefilterall", float64(len(items)))

	for recallType, count := range recallTypeCounts {
		statsd.Gauge(fmt.Sprintf("zplus-engine.retrieval.mergefilter.%s", recallType), float64(count))
	}

	return items, nil
}
