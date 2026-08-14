package split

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
	*model.FrameSplitLogic

	graph string

	name string

	telFunc func(
		ctx context.Context,
		requestCtx *model.FrameRequestContext,
		user *model.FrameUser,
		items []*model.FrameItem,
	) ([][]*model.FrameItem, error)
}

func newTelemetry(name string, config map[string]string) *telemetry {
	t := &telemetry{
		FrameSplitLogic: model.NewFrameSplitLogic(name, config),
		name:            name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.SplitFunc = t.telemetry
	return t
}

func (t *telemetry) telemetry(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	items []*model.FrameItem,
) ([][]*model.FrameItem, error) {
	now := time.Now()

	itemList, err := t.telFunc(ctx, requestCtx, user, items)

	zoneID := requestCtx.GetBizContext().ZoneID

	statsd.Timing(t.timeMetricsName(zoneID), time.Since(now))

	return itemList, err
}

func (t *telemetry) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		zae.Service(),
		"graph", t.graph,
		"split", t.name,
		"zone", cast.ToString(zone),
		"time",
	}, ".")
}
