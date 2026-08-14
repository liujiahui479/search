package bidtruncate

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

func (b *BidTruncate) getFloatCorner(ctx context.Context, items []*model.FrameItem, winnerItems []*model.FrameItem) *model.FrameItem {
	item := b.getFirstItem(ctx, items, winnerItems, false)
	if item == nil {
		return nil
	}
	return item
}

func (b *BidTruncate) getQuery(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem, winnerItems []*model.FrameItem) *model.FrameItem {
	zoneID := requestCtx.GetBizContext().ZoneID
	searchWords := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords
	if (!zone.IsQueryZoneID(zoneID) && zoneID != modelZone.AdZoneAppSearchPage) || len(searchWords) == 0 {
		return nil
	}
	item := b.getFirstItem(ctx, items, winnerItems, true)
	if item == nil {
		return nil
	}
	return item
}

func (b *BidTruncate) getFirstItem(ctx context.Context, items []*model.FrameItem, winnerItems []*model.FrameItem, isSearch bool) *model.FrameItem {
	for _, item := range items {
		if plutusModel.IsExclude(ctx, item, winnerItems) {
			continue
		}
		indexAd := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd
		if isSearch && len(indexAd.GetSearchTerms()) != 0 {
			return item
		}
		if !isSearch {
			return item
		}
	}
	return nil
}
