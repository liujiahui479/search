package cpmthreshfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type EcpmThreshFilter struct {
	*filter.TelemetryFilter
	ECPMThre float64 `inject:"CpmThresh"`
}

func NewEcpmThreshFilter(name string, config map[string]string, ecpmThre float64) *EcpmThreshFilter {
	f := &EcpmThreshFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		ECPMThre:        ecpmThre,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *EcpmThreshFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *EcpmThreshFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if items == nil || len(items) == 0 {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))

	platTreeItems, otherItems := filter.SplitItemsByPlatTree(items)

	if otherItems == nil || len(otherItems) == 0 {
		return platTreeItems, nil
	}

	results = append(results, platTreeItems...)

	for _, item := range otherItems {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		if bizItem.GetRanking().ECPM > f.ECPMThre {
			results = append(results, item)
		}
	}

	return results, nil
}
