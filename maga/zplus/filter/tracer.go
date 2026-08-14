package filter

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	mapset "github.com/deckarep/golang-set/v2"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type tracer struct {
	*logger

	disable bool

	traceRecall bool

	TracingName string `inject:"tracing_name"`

	traceFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func newTracer(name string, config map[string]string) *tracer {
	t := &tracer{
		logger:      newLogger(name, config),
		disable:     config["disable_trace"] == "true",
		traceRecall: config["trace_recall"] == "true",
		TracingName: config["tracing_name"],
	}

	t.logFunc = t.trace

	return t
}

func (t *tracer) trace(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result, err := t.traceFunc(ctx, ctx2, user, items)
	if t.disable {
		return result, err
	}
	recallLogTracing := zplusContext.ZplusContext2(ctx2.GetBizContext().Pandora).RecallLogTracing

	tracing, _ := zplusContext.TracingFromContext(ctx)
	rayTracing, _ := zplusContext.RayTracingFromContext(ctx)

	zoneID := ctx2.GetBizContext().ZoneID
	platform := ctx2.GetBizContext().PlatformType

	before, after := mapset.NewThreadUnsafeSet(items...), mapset.NewThreadUnsafeSet(result...)
	filtered := before.Difference(after)

	for _, item := range filtered.ToSlice() {
		if item == nil {
			continue
		}
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if bizItem == nil {
			continue
		}
		bizItem.FilterReason = t.name
	}

	count := filtered.Cardinality()

	if t.traceRecall && recallLogTracing != nil {
		recallLogTracing.Recall = strconv.Itoa(len(result))
	}

	if count > 0 && t.TracingName != "" && recallLogTracing != nil {
		recallLogTracing.FilterInfo[t.TracingName] = strconv.Itoa(count)
	}

	if t.traceRecall && tracing != nil {
		tracing.Recall = strconv.Itoa(len(result))
	}

	if count > 0 && t.TracingName != "" && tracing != nil {
		tracing.FilterInfo[t.TracingName] = strconv.Itoa(count)
	}

	if rayTracing != nil && count > 0 {

		keys := make([]string, 0, count)
		for _, item := range filtered.ToSlice() {
			if item == nil {
				continue
			}
			bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
			keys = append(keys, contentIDToString(bizItem.DocID))

			statsd.Increment(buildFilteredMetricName(zoneID, platform, t.name, item.GetBizItem().CreativeID))
		}
		rayTracing.FilteredList[t.name] = append(rayTracing.FilteredList[t.name], keys...)
		rayTracing.Total += count
	}

	return result, err
}

func buildFilteredMetricName(zone, platform int64, reason string, creativeID int64) string {
	return strings.Join([]string{
		"zplus_engine.filtered",
		"zone", strconv.FormatInt(zone, 10),
		"platform", strconv.FormatInt(platform, 10),
		"reason", reason,
		"creative_id", strconv.FormatInt(creativeID, 10),
		"count",
	}, ".")
}

func contentIDToString(id model.FrameUniqueID) string {
	return strconv.FormatInt(id.Id, 10) + ":" + contentTypeToString(id.DocType)
}

func contentTypeToString(typ content.DocType_Type) string {
	switch typ {
	case content.DocType_Answer:
		return "1"
	case content.DocType_Article:
		return "2"
	case content.DocType_ZVideo:
		return "3"
	case content.DocType_Pin:
		return "4"
	}
	return "0"
}
