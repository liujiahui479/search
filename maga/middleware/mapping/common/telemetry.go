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
	mappingReq       = "tower.mapping.app.%s.logic.%s.req"
	mappingItemsStat = "tower.mapping.app.%s.logic.%s.items_len"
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

func (z *Telemetry) GenMappingFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
		statsd.Increment(fmt.Sprintf(mappingReq, z.appName, z.name))
		statsd.TimeInMilliseconds(fmt.Sprintf(mappingItemsStat, z.appName, z.name), float64(len(items)))
		now := time.Now()
		err := next(ctx, requestCtx, user, items)
		statsd.Timing(fmt.Sprintf("%s.graph.%s.mapping.%s.zone.%d.time", z.serviceName, z.graph, z.name, requestCtx.GetBizContext().ZoneID), time.Since(now))
		return err
	}
}
