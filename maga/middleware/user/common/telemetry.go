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
	userReq = "tower.user.app.%s.logic.%s.req"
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

func (z *Telemetry) GenUserFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
		statsd.Increment(fmt.Sprintf(userReq, z.name, z.appName))
		now := time.Now()
		err := next(ctx, requestCtx, user)
		statsd.Timing(fmt.Sprintf("%s.graph.%s.user.%s.zone.%d.time", z.serviceName, z.graph, z.name, requestCtx.GetBizContext().ZoneID), time.Since(now))
		return err
	}
}
