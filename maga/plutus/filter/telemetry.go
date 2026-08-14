package filter

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	creativeFilterMetricsName = "plutus-adserver-service.filter.zone.%d.advertiser.%d.campaign.%d.ad.%d.creative.%d.%s.count"
	userFilterMetricsName     = "plutus-adserver-service.filter.zone.%d.advertiser.%d.%s.count"
	countMetricsName          = "%s.filter.%s.stage.%s.zone.%d.time"
	timeMetricsName           = "%s.graph.%s.filter.%s.zone.%d.time"

	dreamFilterMetrics = "dream_filter_stat.channel.%v.third_zone.%s.service.%s.graph.%s.logic.%s.stage.%s.time"
)

type TelemetryFilter struct {
	*Logger

	name string

	graph string

	TelemetryFilterFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func NewTelemetryFilter(name string, config map[string]string) *TelemetryFilter {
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

	before, now := len(items), time.Now()
	result, err := l.TelemetryFilterFunc(ctx, requestCtx, user, items)
	if err != nil {
		return items, err
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	if len(result) == 0 && len(items) > 0 {
		if requestCtx.GetBizContext().Headers["device_source"] == "oneid" {
			statsd.Increment(fmt.Sprintf("%s.filter.%s.blank.zone.%d", zae.Service(), l.name, zoneID))
		}
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd = fmt.Sprintf("no_ad_filter_%s", l.name)
	}

	l.stateFiltered(ctx, requestCtx, items, result, before)

	statsd.Timing(fmt.Sprintf(timeMetricsName, serviceName, l.graph, l.name, zoneID), time.Since(now))

	return result, nil
}

func (l *TelemetryFilter) stateFiltered(ctx context.Context, requestCtx *model.FrameRequestContext, items, result []*model.FrameItem, before int) {
	serviceName := zae.Service()

	after := len(result)

	zoneID := requestCtx.GetBizContext().ZoneID

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, l.name, "after", zoneID), float64(after))
	filtered := before - after

	statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, serviceName, zoneID, l.name), float64(filtered))

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, l.name, "filtered", zoneID), float64(filtered))

	if zoneID == zone.AdZoneZhiMengFeed {
		statsd.TimeInMilliseconds(fmt.Sprintf(dreamFilterMetrics, requestCtx.GetBizContext().ChannelID, requestCtx.GetBizContext().ThirdZoneID, serviceName, l.graph, l.name, "after"), float64(after))
		statsd.TimeInMilliseconds(fmt.Sprintf(dreamFilterMetrics, requestCtx.GetBizContext().ChannelID, requestCtx.GetBizContext().ThirdZoneID, serviceName, l.graph, l.name, "filtered"), float64(filtered))
		statsd.TimeInMilliseconds(fmt.Sprintf(dreamFilterMetrics, requestCtx.GetBizContext().ChannelID, requestCtx.GetBizContext().ThirdZoneID, serviceName, l.graph, l.name, "before"), float64(before))
	}
	if filtered > 0 {

		go func() {
			filterItem, filterUser := l.getInvalidItems(ctx, items, result)
			l.addUserFilter(zoneID, filterItem, filterUser)
		}()
	}
}

func (l *TelemetryFilter) addUserFilter(zoneID int64, filtered []*model.FrameItem, filterUser map[int64]struct{}) {
	for _, item := range filtered {
		bizItem := item.GetBizItem()
		statsd.Increment(fmt.Sprintf(creativeFilterMetricsName, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID, l.name))
	}
	for id := range filterUser {
		statsd.Increment(fmt.Sprintf(userFilterMetricsName, zoneID, id, l.name))
	}
}

func (l *TelemetryFilter) getInvalidItems(ctx context.Context, before, after []*model.FrameItem) ([]*model.FrameItem, map[int64]struct{}) {

	afterCreativesSet := make(map[int64]struct{}, len(after))
	afterUserSet := make(map[int64]struct{}, len(after))
	for _, item := range after {
		afterCreativesSet[plutusModel.GetCreativeID(ctx, item)] = struct{}{}
		afterUserSet[item.GetBizItem().UserID] = struct{}{}
	}

	filtered := make([]*model.FrameItem, 0, len(before)-len(after))

	filteredUser := make(map[int64]struct{}, len(before)-len(after))
	for _, item := range before {
		if _, exists := afterCreativesSet[plutusModel.GetCreativeID(ctx, item)]; !exists {
			filtered = append(filtered, item)
		}
		userID := item.GetBizItem().UserID
		if _, exists := afterUserSet[userID]; !exists {
			filteredUser[userID] = struct{}{}
		}
	}

	return filtered, filteredUser
}
