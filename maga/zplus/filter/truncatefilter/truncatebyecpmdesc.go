package truncatefilter

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type TruncateByEcpmDescFilter struct {
	*filter.TelemetryFilter

	Max int `inject:"max"`
}

func NewTruncateByEcpmDescFilter(name string, config map[string]string, max int) *TruncateByEcpmDescFilter {
	f := &TruncateByEcpmDescFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		Max:             max,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *TruncateByEcpmDescFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *TruncateByEcpmDescFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	limit := f.Max
	requestLimit := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Limit
	if requestLimit > 0 {
		limit = requestLimit
	}

	platTreeItems, otherItems := filter.SplitItemsByPlatTree(items)

	sort.Sort(filter.OrderByECPMDesc(otherItems))

	if len(otherItems) <= limit {
		return append(platTreeItems, otherItems...), nil
	}

	return append(platTreeItems, otherItems[:limit]...), nil
}
