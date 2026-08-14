package recall

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	requestmodel "git.in.zhihu.com/ad-engine/tower/maga/util/requestmodel"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	userMatchAds = "plutus-adserver-service.recall.zone.%d.advertiser.%d.campaign.%d.ad.%d.creative.%d.return.count"
)

type telemetry struct {
	*model.FrameRecaller

	graph string

	name string

	telFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)
}

func newTelemetry(name string, config map[string]string) *telemetry {
	t := &telemetry{
		FrameRecaller: model.NewFrameRecaller(name, config),
		name:          name,
	}
	t.graph = t.GetConfig(model.FrameGraphNameKey)
	t.RecallFunc = t.telemetry
	return t
}

func (t *telemetry) telemetry(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	serviceName := zae.Service()
	now := time.Now()

	items, err := t.telFunc(ctx, requestCtx, user)

	zoneID := requestCtx.GetBizContext().ZoneID

	go t.stateUserMatchAds(ctx, requestCtx, serviceName, zoneID, items)
	if len(items) == 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd = "no_ad_recall"
	}

	statsd.Timing(fmt.Sprintf(plutusModel.TimeMetricsBucket, serviceName, t.graph, "recall", t.name, zoneID), time.Since(now))

	return items, err
}

func (t *telemetry) stateUserMatchAds(ctx context.Context, requestCtx *model.FrameRequestContext, serviceName string, zoneID int64, items []*model.FrameItem) {
	quickAppItemCount := 0
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
			quickAppItemCount++
		}
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Bottom {
			continue
		}
		bizItem := item.GetBizItem()
		statsd.Increment(fmt.Sprintf(userMatchAds, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID))
	}
	requestmodel.LogQuickAppItemNum(quickAppItemCount, requestCtx, "retrieval")
}
