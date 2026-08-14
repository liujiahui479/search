package adservertail

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

const (
	requestBucket   = "%s.process.req.%d.%d.count"
	prefetchRequest = "%s.process.prefetch_req.%d.%d.count"

	deliverBucket    = "%s.process.deliver.%d.%d.count"
	deliverNoAd      = "%s.process.noad.%d.%d.count"
	prefetchDeliver  = "%s.process.prefetch_deliver.%d.%d.count"
	notBottomDeliver = "%s.process.not_bottom.%d.%d.count"

	bottomAd  = "%s.process.bottom.%d.%d.%d.%d.%d.%d.count"
	deliverAd = "plutus-adserver-service.process.delivery.%d.%d.%d.%d.%d.%d.count"
)

func (m *TailMapper) doGF(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) {
	zoneID := requestCtx.GetBizContext().ZoneID
	platform := requestCtx.GetBizContext().PlatformType
	prefetch := requestCtx.GetBizContext().Prefetch

	if prefetch {
		statsd.Count(fmt.Sprintf(prefetchRequest, zae.Service(), platform, zoneID), int64(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdCount))
	} else {
		statsd.Count(fmt.Sprintf(requestBucket, zae.Service(), platform, zoneID), int64(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdCount))
	}

	if !prefetch && len(items) == 0 {
		statsd.Increment(fmt.Sprintf(deliverNoAd, zae.Service(), platform, zoneID))
	}

	for _, item := range items {
		if item == nil {
			continue
		}

		if prefetch {
			statsd.Increment(fmt.Sprintf(prefetchDeliver, zae.Service(), platform, zoneID))
			continue
		}

		statsd.Increment(fmt.Sprintf(deliverBucket, zae.Service(), platform, zoneID))
		bizItem := item.GetBizItem()

		statsd.Increment(fmt.Sprintf(deliverAd, platform, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID))

		if plutusModel.GetBottom(ctx, item) {
			statsd.Increment(fmt.Sprintf(bottomAd, zae.Service(), platform, zoneID, bizItem.UserID, bizItem.CampaignID, bizItem.AdID, bizItem.CreativeID))
		} else {
			statsd.Increment(fmt.Sprintf(notBottomDeliver, zae.Service(), platform, zoneID))
		}
	}
}
