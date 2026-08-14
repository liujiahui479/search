package target

import (
	"context"
	"strings"
	"time"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

type telemetry struct {
	*model.FrameConsumeLogic

	graph string

	name string

	telFunc func(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser) error
}

func newTelemetry(name string, config map[string]string) *telemetry {
	t := &telemetry{
		FrameConsumeLogic: model.NewFrameConsumeLogic(name, config),
		name:              name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.ConsumeFunc = t.telemetry
	return t
}

func (t *telemetry) telemetry(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser) error {
	now := time.Now()

	err := t.telFunc(ctx, ctx2, user)

	zoneID := ctx2.GetBizContext().ZoneID

	statsd.Timing(t.timeMetricsName(zoneID), time.Since(now))

	return err
}

func (t *telemetry) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		zae.Service(),
		"graph", t.graph,
		"target", t.name,
		"zone", cast.ToString(zone),
		"time",
	}, ".")
}
