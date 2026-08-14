package viewfilter

import (
	"context"
	"slices"
	"time"

	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

// @TYPE: filter
type IntervalFilter struct {
	*telemetry.TelemetryFilter

	Hour int `config:"interval_hour"`
}

func (f *IntervalFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	f.TelemetryFunc = f.filter
	return f, nil
}

func (f *IntervalFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if config.GetInt("deliver_view_switch", 0) != 1 {
		return items, nil
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if pandoraCtx.Deliver.UserViewData5311 == nil {
		return nil, nil
	}
	if len(pandoraCtx.Deliver.UserViewData5311) == 0 {
		return items, nil
	}
	rst := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		if f.check(requestCtx, item, pandoraCtx.Deliver.UserViewData5311[item.GetBizItem().UserID]) {
			rst = append(rst, item)
		}
	}

	return rst, nil
}

func (f *IntervalFilter) check(requestCtx *model.FrameRequestContext, item *model.FrameItem, data []int64) bool {
	if len(data) == 0 {
		return true
	}
	cfg := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Config[item.GetBizItem().UserID]
	if cfg == nil {
		return false
	}

	interval := f.Hour
	if cfg.ViewIntervalHour > 0 {
		interval = cfg.ViewIntervalHour
	}

	return slices.Max(data)+int64(time.Hour/time.Second)*int64(interval) < requestCtx.GetBizContext().Timestamp.Unix()
}
