package recall

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type TelemetryRecall struct {
	*Logger

	graph string

	name string

	TelemetryRecallFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)
}

func NewTelemetry(name string, config map[string]string) *TelemetryRecall {
	re := regexp.MustCompile(`Index\d+`)
	name = re.ReplaceAllString(name, "")
	t := &TelemetryRecall{
		Logger: newLogger(name, config),
		name:   name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.LogFunc = t.telemetry
	return t
}

func (t *TelemetryRecall) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	serviceName := zae.Service()
	now := time.Now()
	items, err := t.TelemetryRecallFunc(ctx, requestCtx, user)
	statsd.Timing(fmt.Sprintf("%s.graph.%s.recall.%s.zone.%d.time", serviceName, t.graph, t.name, requestCtx.GetBizContext().ZoneID), time.Since(now))
	return items, err
}
