package bidsort

import (
	"context"
	"sort"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: rank
type BidSort struct {
	*model.FrameSortLogic
}

func (b *BidSort) InitLogic(name string, config map[string]string) (any, error) {
	b.FrameSortLogic = model.NewFrameSortLogic(name, config)
	b.SortFunc = b.Sort
	return b, nil
}

func (b *BidSort) Sort(_ context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	adxCtx := adxContext.AdxContext(reqCtx.GetBizContext().Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	sort.Slice(items, func(i, j int) bool {
		ri, rj := items[i], items[j]
		riItem := adxItem.AdxItem(ri.GetBizItem().Pandora)
		rjItem := adxItem.AdxItem(rj.GetBizItem().Pandora)

		if riItem.Priority == rjItem.Priority {

			if riItem.GetPDBWeight() > rjItem.GetPDBWeight() {
				return true
			}

			if riItem.GetBidPrice() == rjItem.GetBidPrice() {
				return i < j
			}

			return riItem.GetBidPrice() > rjItem.GetBidPrice()
		}

		return riItem.Priority > rjItem.Priority
	})
	return items, nil
}
