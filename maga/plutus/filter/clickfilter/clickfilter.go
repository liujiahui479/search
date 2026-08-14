package clickfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/clickfreqdb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type ClickFilter struct {
	Darwin *clickfreqdb.ClickFreqDB `inject:"darwin"`
}

func (cf *ClickFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	advLimit, uuidLimit := cf.Darwin.Get()
	if len(advLimit) == 0 && len(uuidLimit) == 0 {
		return items, nil
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	advData, uuidData := pandoraCtx.AdvertiserClick, pandoraCtx.ProductUUIDClick
	if len(advData) == 0 && len(uuidData) == 0 {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		limit := advLimit[item.GetBizItem().UserID]
		if limit > 0 {
			if advData[item.GetBizItem().UserID] < limit {
				result = append(result, item)
			}
			continue
		}

		uuid := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
		limit = uuidLimit[uuid]
		if limit > 0 {
			if uuidData[uuid] < limit {
				result = append(result, item)
			}
			continue
		}
		result = append(result, item)
	}
	return result, nil
}
