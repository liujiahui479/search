package truncate

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
)

// @TYPE: filter
type Truncate struct {
	*telemetry.TelemetryFilter

	Num int `config:"num"`
}

func (tr *Truncate) InitLogic(name string, config map[string]string) (any, error) {
	tr.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	tr.TelemetryFunc = tr.filter

	if tr.Num == 0 {
		tr.Num = 10
	}
	return tr, nil
}

func (tr *Truncate) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) <= tr.Num {
		return items, nil
	}
	return items[0:tr.Num], nil
}
