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
	mergeReq        = "tower.merge.app.%s.logic.%s.req"
	mergeInputStat  = "tower.merge.app.%s.logic.%s.input_lists_len"
	mergeOutputStat = "tower.merge.app.%s.logic.%s.output_items_len"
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

func (z *Telemetry) GenMergeFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
		statsd.Increment(fmt.Sprintf(mergeReq, z.appName, z.name))
		statsd.TimeInMilliseconds(fmt.Sprintf(mergeInputStat, z.appName, z.name), float64(len(itemLists)))
		now := time.Now()
		result, err := next(ctx, requestCtx, user, itemLists)
		statsd.TimeInMilliseconds(fmt.Sprintf(mergeOutputStat, z.appName, z.name), float64(len(result)))
		statsd.Timing(fmt.Sprintf("%s.graph.%s.merge.%s.zone.%d.time", z.serviceName, z.graph, z.name, requestCtx.GetBizContext().ZoneID), time.Since(now))
		return result, err
	}
}
