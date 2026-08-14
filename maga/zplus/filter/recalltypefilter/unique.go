package recalltypefilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"

	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type UniqRecallTypeFilter struct {
	*filter.TelemetryFilter
}

func NewUniqRecallTypeFilter(name string, config map[string]string) *UniqRecallTypeFilter {
	f := &UniqRecallTypeFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *UniqRecallTypeFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *UniqRecallTypeFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	set := make(map[model.FrameUniqueID]*model.FrameItem, len(items))
	recallTypeCounts := make(map[zplusItem.RecallType]int)
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if firstItem, ok := set[bizItem.DocID]; ok {
			firstBizItem := zplusItem.ZplusItem2(firstItem.GetBizItem().Pandora)
			firstCommonItem := firstItem.GetCommonItem()
			oldUniqueRecallType := zplusItem.RecallType(firstCommonItem.RecallIndex())
			firstBizItem.GetRecall().Types = append(firstBizItem.GetRecall().Types, bizItem.GetRecall().Types...)
			minRecallType := zplusItem.MinRecallTypes(bizItem.GetRecall().Types)
			firstCommonItem.SetRecallIndex(int(zplusItem.MinRecallType(zplusItem.RecallType(firstCommonItem.RecallIndex()), minRecallType)))

			if oldUniqueRecallType != zplusItem.RecallType(firstCommonItem.RecallIndex()) {
				recallTypeCounts[oldUniqueRecallType]--
				recallTypeCounts[zplusItem.RecallType(firstCommonItem.RecallIndex())]++
			}
			continue
		}
		set[bizItem.DocID] = item
		item.GetCommonItem().SetRecallIndex(int(zplusItem.MinRecallTypes(bizItem.GetRecall().Types)))

		recallTypeCounts[zplusItem.RecallType(item.GetCommonItem().RecallIndex())]++
		result = append(result, item)
		statsd.Count(fmt.Sprintf("zplus-engine.recall.content.%d.index.%d", item.GetCommonItem().Id().GetId(), zplusItem.RecallType(item.GetCommonItem().RecallIndex())), 1)
	}

	statsd.Gauge("zplus-engine.retrieval.mergeall", float64(len(result)))

	statsd.Count("zplus-engine.retrieval.merge_request", 1)

	if len(result) == 0 {
		statsd.Count("zplus-engine.retrieval.merge_zero", 1)
	}

	for recallType, count := range recallTypeCounts {
		statsd.Gauge(fmt.Sprintf("zplus-engine.retrieval.merge.%s", recallType), float64(count))
	}
	return result, nil
}
