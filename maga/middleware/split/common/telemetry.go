package common

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	splitReq        = "tower.split.app.%s.logic.%s.req"
	splitInputStat  = "tower.split.app.%s.logic.%s.input_items_len"
	splitOutputStat = "tower.split.app.%s.logic.%s.output_lists_len"
)

type Telemetry struct {
	name string

	appName     string
	serviceName string
	graph       string
}

func NewTelemetry(name string, config map[string]string) *Telemetry {
	return &Telemetry{
		name:        name,
		appName:     zae.App(),
		serviceName: zae.Service(),
		graph:       config[model.FrameGraphNameKey],
	}
}

func (z *Telemetry) GenSplitFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error)) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error) {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error) {
		statsd.Increment(fmt.Sprintf(splitReq, z.appName, z.name))
		statsd.TimeInMilliseconds(fmt.Sprintf(splitInputStat, z.appName, z.name), float64(len(items)))
		now := time.Now()
		result, err := next(ctx, requestCtx, user, items)
		statsd.TimeInMilliseconds(fmt.Sprintf(splitOutputStat, z.appName, z.name), float64(len(result)))
		statsd.Timing(fmt.Sprintf("%s.graph.%s.split.%s.zone.%d.time", z.serviceName, z.graph, z.name, requestCtx.GetBizContext().ZoneID), time.Since(now))
		return result, err
	}
}
