package admerge

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/merge"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: recall
type AdMerge struct {
	*merge.TelemetryMerge
}

func (a *AdMerge) InitLogic(name string, config map[string]string) (any, error) {
	a.TelemetryMerge = merge.NewTelemetryMerge(name, config)
	a.TelemetryMergeFunc = a.Merge
	return a, nil
}

func (a *AdMerge) Merge(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	items := make([]*model.FrameItem, 0, len(itemLists))
	for _, item := range itemLists {
		if len(item) == 0 {
			continue
		}
		items = append(items, item...)
	}
	return items, nil
}
