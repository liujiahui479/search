package deliveryfilter

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type DeliverXFilter struct {
	*filter.TelemetryFilter
}

func NewDeliverXFilter(name string, config map[string]string) *DeliverXFilter {
	f := &DeliverXFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *DeliverXFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

const statsdNotFoundDeliverxData = "zplus-engine.not_found.deliverx.data.count"

func (f *DeliverXFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	bizCtx := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)

	if !bizCtx.SecondBrush {
		return items, nil
	}

	zaReqID, ok := requestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID]
	if !ok || zaReqID == "" {
		return items, nil
	}

	deliverX := bizCtx.Internal.DeliverX
	if len(deliverX) == 0 {
		statsd.Increment(statsdNotFoundDeliverxData)
		return nil, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		contentTypeIDStr := fmt.Sprintf("%s:%d", strings.ToLower(bizItem.Creative.ContentType), bizItem.Creative.ContentID)
		if slices.Contains(deliverX, contentTypeIDStr) {
			continue
		}
		result = append(result, item)
	}

	return result, nil
}
