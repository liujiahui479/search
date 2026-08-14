package filter

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	timeMetricsName = "%s.graph.%s.filter.%s.zone.%d.time"
)

type TelemetryFilter struct {
	*Logger

	name string

	graph string

	TelemetryFilterFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func NewTelemetryFilter(name string, config map[string]string) *TelemetryFilter {
	re := regexp.MustCompile(`Index\d+`)
	name = re.ReplaceAllString(name, "")
	l := &TelemetryFilter{
		Logger: NewLogger(name, config),
		name:   name,
	}
	l.graph = l.GetConfig(model.FrameGraphNameKey)
	l.LogFunc = l.telemetry
	return l
}

func (l *TelemetryFilter) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	serviceName := zae.Service()

	now := time.Now()
	result, err := l.TelemetryFilterFunc(ctx, requestCtx, user, items)
	if err != nil {
		return items, err
	}

	statsd.Timing(fmt.Sprintf(timeMetricsName, serviceName, l.graph, l.name, requestCtx.GetBizContext().ZoneID), time.Since(now))
	return result, nil
}
