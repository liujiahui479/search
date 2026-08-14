package common

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	recallReq          = "tower.recall.app.%s.logic.%s.req"
	recallItemsLenStat = "tower.recall.app.%s.logic.%s.items_len"

	userMatchAds = "plutus-adserver-service.recall.zone.%d.advertiser.%d.campaign.%d.ad.%d.creative.%d.return.count"
)

type Telemetry struct {
	name string

	appName     string
	serviceName string
	graph       string
}

func NewTelemetry(name string, config map[string]string) *Telemetry {
	return &Telemetry{
		name:        name,
		appName:     zae.App(),
		serviceName: zae.Service(),
		graph:       config[model.FrameGraphNameKey],
	}
}

func (z *Telemetry) GenRecallFunc(next func(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)) func(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	return func(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
		statsd.Increment(fmt.Sprintf(recallReq, z.name, z.appName))
		now := time.Now()
		result, err := next(ctx, reqContext, user)
		statsd.TimeInMilliseconds(fmt.Sprintf(recallItemsLenStat, z.appName, z.name), float64(len(result)))
		statsd.Timing(fmt.Sprintf("%s.graph.%s.recall.%s.zone.%d.time", z.serviceName, z.graph, z.name, reqContext.GetBizContext().ZoneID), time.Since(now))
		go z.stateUserMatchAds(ctx, z.serviceName, reqContext.GetBizContext().ZoneID, result)
		return result, err
	}
}

func (t *Telemetry) stateUserMatchAds(ctx context.Context, serviceName string, zoneID int64, items []*model.FrameItem) {
	for _, item := range items {
		bizItem := item.GetBizItem()
		statsd.Increment(fmt.Sprintf(userMatchAds, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID))
	}
}
