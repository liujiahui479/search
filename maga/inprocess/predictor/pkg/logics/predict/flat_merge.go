package predict

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/adx/merge"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type FlatMerger struct {
	*model.FrameReduceLogic
}

func NewFlatMerger(name string, config map[string]string) *FlatMerger {
	merge.NewTelemetryMerge(name, config)
	m := &FlatMerger{
		FrameReduceLogic: model.NewFrameReduceLogic(name, config),
	}
	m.ReduceFunc = m.merge
	return m
}

func (m *FlatMerger) merge(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	items := make([]*model.FrameItem, 0, len(itemLists))
	for _, item := range itemLists {
		if len(item) == 0 {
			continue
		}
		items = append(items, item...)
	}
	return items, nil
}
