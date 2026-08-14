package mapping

import (
	"context"
	"strconv"
	"strings"
	"time"

	ctx "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/logics/framework"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type telemetry struct {
	*framework.MappingLogic[ctx.Context, user.User, item.Item]

	graph string

	name string

	telFunc func(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func newTelemetry(name string, config map[string]string) *telemetry {
	t := &telemetry{
		MappingLogic: framework.NewMappingLogic[ctx.Context, user.User, item.Item](name, config),
		name:         name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.MappingFunc = t.telemetry
	return t
}

func (t *telemetry) telemetry(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	now := time.Now()

	_, err := t.telFunc(ctx, ctx2, user, items)

	zoneID := ctx2.GetBizContext().ZoneID

	statsd.Timing(t.timeMetricsName(zoneID), time.Since(now))

	countByCostType := t.groupByCostType(items)
	for costType, count := range countByCostType {
		statsd.TimeInMilliseconds(t.costTypeMetricsName(zoneID, costType), float64(count))
	}

	return err
}

func (t *telemetry) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		"zplus-engine",
		"graph", t.graph,
		"mapping", t.name,
		"zone", strconv.FormatInt(zone, 10),
		"time",
	}, ".")
}

func (t *telemetry) groupByCostType(items []*model.FrameItem) map[int8]int64 {

	result := map[int8]int64{
		promotion.CostTypeCPC:  0,
		promotion.CostTypeOCPX: 0,
	}
	for _, item := range items {
		if item == nil {
			continue
		}
		costType := zplusItem.ZplusItem3(item).CostType
		result[costType]++
	}
	return result
}

func (t *telemetry) costTypeMetricsName(zone int64, costType int8) string {
	return strings.Join([]string{
		"zplus-engine",
		"graph", t.graph,
		"mapping", t.name,
		"zone", strconv.FormatInt(zone, 10),
		"cost_type", strconv.FormatInt(int64(costType), 10),
		"time",
	}, ".")
}
