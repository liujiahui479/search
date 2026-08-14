package zplus

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type TelemetryFilter struct {
	graph string

	name string
}

func NewTelemetryFilter(name string, config map[string]string) *TelemetryFilter {
	l := &TelemetryFilter{
		name:  name,
		graph: config[model.FrameGraphNameKey],
	}
	return l
}

func (t *TelemetryFilter) GenFilterFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
		now := time.Now()
		zoneID := requestCtx.GetBizContext().ZoneID

		totalBefore := len(items)
		before := t.groupByCostType(items)

		contentBefore := t.getContentNum(items)
		result, err := next(ctx, requestCtx, user, items)
		if err != nil {
			return items, err
		}

		contentAfter := t.getContentNum(result)
		statsd.TimeInMilliseconds(t.countContentMetricsName("filtered", zoneID), float64(contentBefore-contentAfter))
		statsd.TimeInMilliseconds(t.countContentMetricsName("after", zoneID), float64(contentAfter))

		statsd.Timing(t.timeMetricsName(zoneID), time.Since(now))

		totalAfter := len(result)
		statsd.TimeInMilliseconds(t.countMetricsName("before", zoneID), float64(totalBefore))
		statsd.TimeInMilliseconds(t.countMetricsName("filtered", zoneID), float64(totalBefore-totalAfter))
		statsd.TimeInMilliseconds(t.countMetricsName("after", zoneID), float64(totalAfter))
		after := t.groupByCostType(result)
		for costType, before := range before {
			after := after[costType]
			statsd.TimeInMilliseconds(t.costTypeMetricsName("before", zoneID, costType), float64(before))
			statsd.TimeInMilliseconds(t.costTypeMetricsName("filtered", zoneID, costType), float64(before-after))
			statsd.TimeInMilliseconds(t.costTypeMetricsName("after", zoneID, costType), float64(after))

		}

		t.recordFilterReasonByCreative(requestCtx, user, findFilteredElements(items, result))
		return result, nil
	}

}

func (t *TelemetryFilter) timeMetricsName(zone int64) string {
	return strings.Join([]string{
		"zplus-engine",
		"graph", t.graph,
		"filter", t.name,
		"zone", strconv.FormatInt(zone, 10),
		"time",
	}, ".")
}

func (t *TelemetryFilter) countMetricsName(stage string, zone int64) string {
	return strings.Join([]string{
		"zplus-engine",
		"graph", t.graph,
		"filter", t.name,
		"stage", stage,
		"zone", strconv.FormatInt(zone, 10),
		"time",
	}, ".")
}

func (t *TelemetryFilter) countContentMetricsName(stage string, zone int64) string {
	return strings.Join([]string{
		"zplus-engine",
		"graph", t.graph,
		"filter", t.name,
		"stage", stage,
		"zone", strconv.FormatInt(zone, 10),
		"content",
		"time",
	}, ".")
}

func (t *TelemetryFilter) costTypeMetricsName(stage string, zone int64, costType int8) string {
	return strings.Join([]string{
		"zplus-engine",
		"graph", t.graph,
		"filter", t.name,
		"stage", stage,
		"zone", strconv.FormatInt(zone, 10),
		"cost_type", strconv.FormatInt(int64(costType), 10),
		"time",
	}, ".")
}

func (t *TelemetryFilter) groupByCostType(items []*model.FrameItem) map[int8]int64 {

	result := map[int8]int64{
		promotion.CostTypeCPC:  0,
		promotion.CostTypeOCPX: 0,
	}
	for _, item := range items {
		costType := zplusItem.ZplusItem2(item.GetBizItem().Pandora).CostType
		result[costType]++
	}
	return result
}

func (t *TelemetryFilter) getContentNum(items []*model.FrameItem) int64 {
	contentMap := make(map[string]struct{}, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if bizItem.Creative == nil {
			continue
		}
		contentMap[bizItem.Creative.Content] = struct{}{}
	}

	return int64(len(contentMap))
}

func (t *TelemetryFilter) recordFilterReasonByCreative(requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) {
	const metric = "zplus_engine.filter.xg.%v.%v.%v.%v.count"
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if bizItem.Creative == nil {
			continue
		}
		statsd.Increment(fmt.Sprintf(metric, requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().PlatformType, t.name, item.GetBizItem().CreativeID))
	}
}

func findFilteredElements(original, filtered []*model.FrameItem) []*model.FrameItem {
	filteredMap := make(map[int64]struct{})
	for _, v := range filtered {
		filteredMap[v.GetBizItem().CreativeID] = struct{}{}
	}

	var result []*model.FrameItem
	for _, v := range original {
		if v == nil {
			continue
		}
		if _, found := filteredMap[v.GetBizItem().CreativeID]; !found {
			result = append(result, v)
		}
	}

	return result
}
