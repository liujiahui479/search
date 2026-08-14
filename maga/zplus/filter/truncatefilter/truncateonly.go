package truncatefilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type TruncateOnlyFilter struct {
	*filter.TelemetryFilter

	Max int `inject:"max"`
}

func NewTruncateOnlyFilter(name string, config map[string]string, max int) *TruncateOnlyFilter {
	f := &TruncateOnlyFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		Max:             max,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *TruncateOnlyFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *TruncateOnlyFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_delall_stra"] == "1" {
		return items, nil
	}

	limit := f.Max
	requestLimit := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Limit
	if requestLimit > 0 {
		limit = requestLimit
	}

	platTreeItems, otherItems := filter.SplitItemsByPlatTree(items)

	if len(otherItems) <= limit {
		return append(platTreeItems, otherItems...), nil
	}

	return append(platTreeItems, otherItems[:limit]...), nil
}
