package contentfilter

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type SameContentByEcpmFilter struct {
	*filter.TelemetryFilter
}

func NewSameContentByEcpmFilter(name string, config map[string]string) *SameContentByEcpmFilter {
	f := &SameContentByEcpmFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *SameContentByEcpmFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *SameContentByEcpmFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	sort.Sort(filter.OrderByECPMDesc(items))

	result := make([]*model.FrameItem, 0, len(items))
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		creative := zplusItem.ZplusItem2(item.GetBizItem().Pandora).Creative
		if _, ok := set[creative.Content]; ok {
			continue
		}

		result = append(result, item)
		set[creative.Content] = struct{}{}
	}

	return result, nil
}
