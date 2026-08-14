package truncatefilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type FeedTruncateFilter struct {
	*filter.TelemetryFilter

	Max int `inject:"max"`
}

func (f *FeedTruncateFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *FeedTruncateFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	limit := f.Max
	requestLimit := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Limit
	if requestLimit > 0 {
		limit = requestLimit
	}
	if limit <= 0 || len(items) <= limit {
		return items, nil
	}

	return items[:limit], nil
}
