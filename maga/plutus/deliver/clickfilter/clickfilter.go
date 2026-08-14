package clickfilter

import (
	"context"
	"time"

	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type ClickFilter struct {
	*telemetry.TelemetryFilter

	Hour int `config:"interval_hour"`
}

func (f *ClickFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	f.TelemetryFunc = f.filter
	return f, nil
}

func (f *ClickFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if pandoraCtx.Deliver.UUIDClick == nil {
		return nil, nil
	}

	if len(pandoraCtx.Deliver.UUIDClick) == 0 {
		return items, nil
	}

	now := requestCtx.GetBizContext().Timestamp.Unix()
	apolloInterval := config.GetInt("deliver_uuid_interval_hour", 0)
	rst := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		interval := f.Hour
		if apolloInterval > 0 {
			interval = apolloInterval
		}

		udc := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf
		if udc != nil && udc.UUIDClickIntervalHour > 0 {
			interval = udc.UUIDClickIntervalHour
		}
		if interval == 0 {
			rst = append(rst, item)
			continue
		}

		lastClickTimestamp := pandoraCtx.Deliver.UUIDClick[plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()]
		if lastClickTimestamp+int64(time.Hour/time.Second)*int64(interval) < now {
			rst = append(rst, item)
		}
	}

	return rst, nil
}
