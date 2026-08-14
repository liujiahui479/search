package telemetry

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	creativeFilterMetricsName = "plutus-adserver-service.deliver.filter.zone.%d.advertiser.%d.campaign.%d.ad.%d.creative.%d.%s.count"
	countMetricsName          = "%s.deliver.filter.%s.stage.%s.zone.%d.time"
	timeMetricsName           = "%s.graph.%s.filter.%s.zone.%d.time"
	userFilterMetricsName     = "plutus-adserver-service.deliver.filter.zone.%d.advertiser.%d.%s.count"
)

type TelemetryFilter struct {
	*model.FrameFilterLogic

	graph string

	TelemetryFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func NewTelemetryFilter(name string, config map[string]string) *TelemetryFilter {
	l := &TelemetryFilter{
		FrameFilterLogic: model.NewFrameFilterLogic(name, config),
	}
	l.graph = l.GetConfig(model.FrameGraphNameKey)
	l.FilterFunc = l.telemetry
	return l
}

func (l *TelemetryFilter) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	serviceName := zae.Service()

	before, now := len(items), time.Now()

	result, err := l.TelemetryFunc(ctx, requestCtx, user, items)
	if err != nil {
		return items, err
	}

	zoneID := requestCtx.GetBizContext().ZoneID
	l.stateFiltered(ctx, requestCtx, items, result, before)

	statsd.Timing(fmt.Sprintf(timeMetricsName, serviceName, l.graph, l.Name, zoneID), time.Since(now))

	return result, nil
}

func (l *TelemetryFilter) stateFiltered(ctx context.Context, requestCtx *model.FrameRequestContext, items, result []*model.FrameItem, before int) {
	serviceName := zae.Service()

	after := len(result)

	zoneID := requestCtx.GetBizContext().ZoneID

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, l.Name, "after", zoneID), float64(after))
	filtered := before - after

	statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, serviceName, zoneID, l.Name), float64(filtered))

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, l.Name, "filtered", zoneID), float64(filtered))

	if filtered > 0 {
		go func() {
			filterItem, filterUser := l.getInvalidItems(items, result)
			l.addUserFilter(ctx, zoneID, filterItem, filterUser)
		}()
	}
}

func (l *TelemetryFilter) addUserFilter(_ context.Context, zoneID int64, filtered []*model.FrameItem, filterUser map[int64]struct{}) {
	for _, item := range filtered {
		bizItem := item.GetBizItem()
		statsd.Increment(fmt.Sprintf(creativeFilterMetricsName, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID, l.Name))
	}
	for id := range filterUser {
		statsd.Increment(fmt.Sprintf(userFilterMetricsName, zoneID, id, l.Name))
	}
}

func (l *TelemetryFilter) getInvalidItems(before, after []*model.FrameItem) ([]*model.FrameItem, map[int64]struct{}) {

	afterCreativesSet := make(map[int64]struct{}, len(after))
	afterUserSet := make(map[int64]struct{}, len(after))
	for _, item := range after {
		afterCreativesSet[item.GetBizItem().CreativeID] = struct{}{}
		afterUserSet[item.GetBizItem().UserID] = struct{}{}
	}

	filtered := make([]*model.FrameItem, 0, len(before)-len(after))

	filteredUser := make(map[int64]struct{}, len(before)-len(after))
	for _, item := range before {
		if _, exists := afterCreativesSet[item.GetBizItem().CreativeID]; !exists {
			filtered = append(filtered, item)
		}
		userID := item.GetBizItem().UserID
		if _, exists := afterUserSet[userID]; !exists {
			filteredUser[userID] = struct{}{}
		}
	}
	return filtered, filteredUser
}
