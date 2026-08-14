package user

import (
	"context"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type telemetry struct {
	*model.FrameUserLogic

	graph string

	name string

	telFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error
}

func newTelemetry(name string, config map[string]string) *telemetry {
	t := &telemetry{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		name:           name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.UserFunc = t.telemetry
	return t
}

func (t *telemetry) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	now := time.Now()

	err := t.telFunc(ctx, requestCtx, user)

	statsd.Timing(t.timeMetricsName(requestCtx.GetBizContext().ZoneID), time.Since(now))

	return err
}

func (t *telemetry) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		zae.Service(),
		"graph", t.graph,
		"fetch", t.name,
		"zone", cast.ToString(zone),
		"time",
	}, ".")
}
