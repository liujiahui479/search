package closed

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

type CloseFilter struct {
	*filter.TelemetryFilter
}

func (cf *CloseFilter) InitLogic(name string, config map[string]string) (any, error) {
	cf.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	cf.TelemetryFilterFunc = cf.Filter
	return cf, nil
}

func (cf *CloseFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch {
		return items, nil
	}

	if zone.IsNegFeedbackZones(requestCtx.GetBizContext().ZoneID) {
		return items, nil
	}

	productClosed := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ProductClose
	now := requestCtx.GetBizContext().Timestamp.Unix()
	results := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		if cf.check(ctx, item, now, productClosed) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (cf *CloseFilter) check(_ context.Context, item *model.FrameItem, now int64, productClose map[int64]int64) bool {
	if len(productClose) == 0 {
		return true
	}

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	id := pandoraItem.IndexAd.GetProductUUID()
	if ts, ok := productClose[id]; ok && ts > now-ProductCloseFilterDays {
		return false
	}
	return true
}
