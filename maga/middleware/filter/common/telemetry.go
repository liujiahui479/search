package common

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"time"
)

const (
	userFilterMetricsName = "%s.filter.zone.%d.advertiser.%d.campaign.%d.ad.%d.creative.%d.%s.count"
	countMetricsName      = "%s.filter.%s.stage.%s.zone.%d.time"
	timeMetricsName       = "%s.graph.%s.filter.%s.zone.%d.time"
)

type TelemetryFilter struct {
	name string

	graph       string
	serviceName string
}

func NewTelemetryFilter(name string, config map[string]string) *TelemetryFilter {
	l := &TelemetryFilter{
		serviceName: zae.Service(),
		name:        name,
		graph:       config[model.FrameGraphNameKey],
	}
	return l
}

func (l *TelemetryFilter) GenFilterFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

		serviceName := zae.Service()

		before, now := len(items), time.Now()

		result, err := next(ctx, requestCtx, user, items)
		if err != nil {
			return items, err
		}

		zoneID := requestCtx.GetBizContext().ZoneID

		if len(result) == 0 && len(items) > 0 && requestCtx.GetBizContext().Headers["device_source"] == "oneid" {
			statsd.Increment(fmt.Sprintf("%s.filter.%s.blank.zone.%d", zae.Service(), l.name, zoneID))
		}

		l.stateFiltered(ctx, requestCtx, items, result, before)

		statsd.Timing(fmt.Sprintf(timeMetricsName, serviceName, l.graph, l.name, zoneID), time.Since(now))

		return result, nil
	}
}

func (l *TelemetryFilter) stateFiltered(ctx context.Context, requestCtx *model.FrameRequestContext, items, result []*model.FrameItem, before int) {
	serviceName := zae.Service()

	after := len(result)

	zoneID := requestCtx.GetBizContext().ZoneID

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, l.name, "after", zoneID), float64(after))
	filtered := before - after

	statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, serviceName, zoneID, l.name), float64(filtered))

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, l.name, "filtered", zoneID), float64(filtered))

	if filtered > 0 {

		go l.addUserFilter(ctx, serviceName, zoneID, l.getInvalidItems(ctx, items, result))
	}
}

func (l *TelemetryFilter) addUserFilter(_ context.Context, serviceName string, zoneID int64, filtered []*model.FrameItem) {
	for _, item := range filtered {
		bizItem := item.GetBizItem()
		statsd.Increment(fmt.Sprintf(userFilterMetricsName, serviceName, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID, l.name))
	}
}

func (l *TelemetryFilter) getInvalidItems(ctx context.Context, before, after []*model.FrameItem) []*model.FrameItem {

	afterCreativesSet := make(map[int64]struct{}, len(after))
	for _, item := range after {
		afterCreativesSet[plutusModel.GetCreativeID(ctx, item)] = struct{}{}
	}

	filtered := make([]*model.FrameItem, 0, len(before)-len(after))
	for _, item := range before {
		if _, exists := afterCreativesSet[plutusModel.GetCreativeID(ctx, item)]; !exists {
			filtered = append(filtered, item)
		}
	}
	return filtered
}
