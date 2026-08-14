package prehandle

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

type TelemetryPreparer struct {
	*Logger

	name string

	graph string

	TelemetryPreparerFunc func(
		ctx context.Context,
		requestCtx *model.FrameRequestContext,
		user *model.FrameUser,
	) (bool, error)
}

func NewTelemetryPreparer(name string, config map[string]string) *TelemetryPreparer {
	l := &TelemetryPreparer{
		Logger: NewLogger(name, config),
		name:   name,
	}

	l.graph = l.GetConfig(model.FrameGraphNameKey)
	l.LogFunc = l.telemetry
	return l
}

func (l *TelemetryPreparer) telemetry(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) (bool, error) {
	now := time.Now()

	validate, err := l.TelemetryPreparerFunc(ctx, requestCtx, user)
	if err != nil {
		return validate, err
	}

	zoneID := requestCtx.GetBizContext().ZoneID

	if !validate {
		reason := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd
		statsd.Increment(l.countMetricsName(zoneID, reason))
	}

	statsd.Timing(l.timeMetricsName(zoneID), time.Since(now))

	return validate, err
}

func (l *TelemetryPreparer) countMetricsName(zone int64, reason string) string {
	return strings.Join([]string{
		zae.Service(),
		"graph", l.graph,
		"pre", l.name,
		"zone", strconv.FormatInt(zone, 10),
		"reason", reason,
	}, ".")
}

func (l *TelemetryPreparer) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		zae.Service(),
		"graph", l.graph,
		"pre", l.name,
		"zone", cast.ToString(zone),
		"time",
	}, ".")
}
