package truncatefilter

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
)

type TruncateFilter struct {
	*filter.TelemetryFilter

	Max int `inject:"max"`
}

func NewTruncateFilter(name string, config map[string]string, max int) *TruncateFilter {
	f := &TruncateFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		Max:             max,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *TruncateFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *TruncateFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) <= f.Max {
		return items, nil
	}
	return items[:f.Max], nil
}
