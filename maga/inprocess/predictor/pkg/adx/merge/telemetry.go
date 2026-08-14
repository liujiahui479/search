package merge

import (
	"context"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type TelemetryMerge struct {
	*Logger

	graph string

	name string

	TelemetryMergeFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)
}

func NewTelemetryMerge(name string, config map[string]string) *TelemetryMerge {
	t := &TelemetryMerge{
		Logger: NewLogger(name, config),
		name:   name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.LogFunc = t.telemetry
	return t
}

func (t *TelemetryMerge) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	now := time.Now()

	items, err := t.TelemetryMergeFunc(ctx, requestCtx, user, itemLists)

	statsd.Timing(t.timeMetricsName(requestCtx.GetBizContext().ZoneID), time.Since(now))

	return items, err
}

func (t *TelemetryMerge) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		zae.Service(),
		"graph", t.graph,
		"reduce", t.name,
		"zone", cast.ToString(zone),
		"time",
	}, ".")
}
