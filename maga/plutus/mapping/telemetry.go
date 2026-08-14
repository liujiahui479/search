package mapping

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

type telemetry struct {
	*model.FrameMappingLogic

	graph string

	name string

	telFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func newTelemetry(name string, config map[string]string) *telemetry {
	t := &telemetry{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		name:              name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.MappingFunc = t.telemetry
	return t
}

func (t *telemetry) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	now := time.Now()

	_, err := t.telFunc(ctx, requestCtx, user, items)

	zoneID := requestCtx.GetBizContext().ZoneID

	statsd.Timing(fmt.Sprintf(plutusModel.TimeMetricsBucket, zae.Service(), t.graph, "mapping", t.name, zoneID), time.Since(now))

	return err
}
