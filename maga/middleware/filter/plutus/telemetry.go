package plutus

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
	name string

	graph string
}

func NewTelemetryFilter(name string, config map[string]string) *TelemetryFilter {
	return &TelemetryFilter{
		name:  name,
		graph: config[model.FrameGraphNameKey],
	}
}

func (t *TelemetryFilter) GenFilterFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

		serviceName := zae.Service()

		before, now := len(items), time.Now()

		result, err := next(ctx, requestCtx, user, items)
		if err != nil {
			return items, err
		}

		zoneID := requestCtx.GetBizContext().ZoneID

		if len(result) == 0 && len(items) > 0 {
			if requestCtx.GetBizContext().Headers["device_source"] == "oneid" {
				statsd.Increment(fmt.Sprintf("%s.filter.%s.blank.zone.%d", zae.Service(), t.name, zoneID))
			}
			plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd = fmt.Sprintf("no_ad_filter_%s", t.name)
		}

		t.stateFiltered(ctx, requestCtx, items, result, before)

		statsd.Timing(fmt.Sprintf(timeMetricsName, serviceName, t.graph, t.name, zoneID), time.Since(now))

		return result, nil
	}
}

func (t *TelemetryFilter) stateFiltered(ctx context.Context, requestCtx *model.FrameRequestContext, items, result []*model.FrameItem, before int) {
	serviceName := zae.Service()

	after := len(result)

	zoneID := requestCtx.GetBizContext().ZoneID

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, t.name, "after", zoneID), float64(after))
	filtered := before - after

	statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, serviceName, zoneID, t.name), float64(filtered))

	statsd.TimeInMilliseconds(fmt.Sprintf(countMetricsName, serviceName, t.name, "filtered", zoneID), float64(filtered))

	if zoneID == zone.AdZoneZhiMengFeed {
		statsd.TimeInMilliseconds(fmt.Sprintf(dreamFilterMetrics, requestCtx.GetBizContext().ChannelID, requestCtx.GetBizContext().ThirdZoneID, serviceName, t.graph, t.name, "after"), float64(after))
		statsd.TimeInMilliseconds(fmt.Sprintf(dreamFilterMetrics, requestCtx.GetBizContext().ChannelID, requestCtx.GetBizContext().ThirdZoneID, serviceName, t.graph, t.name, "filtered"), float64(filtered))
		statsd.TimeInMilliseconds(fmt.Sprintf(dreamFilterMetrics, requestCtx.GetBizContext().ChannelID, requestCtx.GetBizContext().ThirdZoneID, serviceName, t.graph, t.name, "before"), float64(before))
	}

	if filtered > 0 {

		go func() {
			filterItem, filterUser := t.getInvalidItems(ctx, items, result)
			t.addUserFilter(zoneID, filterItem, filterUser)
		}()
	}

}

func (t *TelemetryFilter) addUserFilter(zoneID int64, filtered []*model.FrameItem, filterUser map[int64]struct{}) {
	for _, item := range filtered {
		bizItem := item.GetBizItem()
		statsd.Increment(fmt.Sprintf(creativeFilterMetricsName, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID, t.name))
	}
	for id := range filterUser {
		statsd.Increment(fmt.Sprintf(userFilterMetricsName, zoneID, id, t.name))
	}
}

func (t *TelemetryFilter) getInvalidItems(ctx context.Context, before, after []*model.FrameItem) ([]*model.FrameItem, map[int64]struct{}) {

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
