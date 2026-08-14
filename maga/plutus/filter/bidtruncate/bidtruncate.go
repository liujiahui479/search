package bidtruncate

import (
	"context"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

const maxSelfWelfareDeeplinkCount = 5

// @TYPE: filter
type BidTruncate struct {
	*filter.TelemetryFilter
}

func (b *BidTruncate) InitLogic(name string, config map[string]string) (any, error) {
	b.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	b.TelemetryFilterFunc = b.Truncate
	return b, nil
}

func (b *BidTruncate) Truncate(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	ret := make([]*model.FrameItem, 0, pandoraCtx.AdCount)

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppRewardSelfWelfare {
		deeplinkItems := b.getDeeplinkItems(items)
		deeplinkLimit := maxSelfWelfareDeeplinkCount
		if deeplinkLimit > pandoraCtx.AdCount {
			deeplinkLimit = pandoraCtx.AdCount
		}
		for len(ret) < deeplinkLimit {
			winner := b.getWinner(ctx, requestCtx, deeplinkItems, ret)
			if winner == nil {
				break
			}
			plutusModel.SetSuggestion(ctx, winner, plutusModel.RankSuggestionCPC)
			ret = append(ret, winner)
		}
	}
	for len(ret) < pandoraCtx.AdCount {
		winner := b.getWinner(ctx, requestCtx, items, ret)
		if winner == nil {
			break
		}
		plutusModel.SetSuggestion(ctx, winner, plutusModel.RankSuggestionCPC)
		ret = append(ret, winner)
	}
	return ret, nil
}

func (b *BidTruncate) getDeeplinkItems(items []*model.FrameItem) []*model.FrameItem {
	deeplinkItems := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.Deeplink != "" {
			deeplinkItems = append(deeplinkItems, item)
		}
	}
	return deeplinkItems
}

func (b *BidTruncate) getWinner(ctx context.Context, requestCtx *model.FrameRequestContext, items, winnerItems []*model.FrameItem) *model.FrameItem {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneFloatCorner {
		return b.getFloatCorner(ctx, items, winnerItems)
	}
	if maxItem := b.getQuery(ctx, requestCtx, items, winnerItems); maxItem != nil {
		return maxItem
	}
	return b.getMaxEcpm(ctx, items, winnerItems, requestCtx.GetBizContext().ZoneID)
}

func (b *BidTruncate) getMaxEcpm(ctx context.Context, items []*model.FrameItem, winnerItems []*model.FrameItem, zoneIDs int64) *model.FrameItem {
	var maxItem *model.FrameItem
	maxCount := 0
	isMIconZone := zone.IsMIconZone(zoneIDs)
	for _, item := range items {
		if plutusModel.IsExclude(ctx, item, winnerItems) {
			continue
		}
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		carouselItems := pandoraItem.CarouselItems
		if len(carouselItems) > 0 && !b.carouselExclude(ctx, carouselItems, winnerItems) {
			continue
		}

		if isMIconZone && len(carouselItems) == 0 && pandoraItem.IndexCreative.GetNewTemplateName_() == creativedb.TemplateVideoPlutus {
			continue
		}
		if maxItem == nil {
			maxItem = item
			maxCount = 1
			continue
		}
		if b.getEcpmScore(item) < b.getEcpmScore(maxItem) {
			break
		}
		maxCount++
		if rand.Intn(maxCount) == 0 {
			maxItem = item
		}
	}
	return maxItem
}

func (b *BidTruncate) getEcpmScore(item *model.FrameItem) float64 {
	pandora := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ecpmScore := pandora.EcpmScore
	if pandora.CarouselEcpmScore > 0 {
		ecpmScore = pandora.CarouselEcpmScore
	}
	return ecpmScore
}

func (b *BidTruncate) carouselExclude(ctx context.Context, carouselItems []*model.FrameItem, winnerItems []*model.FrameItem) bool {
	for _, item := range carouselItems {
		if plutusModel.IsExclude(ctx, item, winnerItems) {
			return false
		}
	}
	return true
}
