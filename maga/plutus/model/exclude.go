package model

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

func IsExclude(ctx context.Context, item *model.FrameItem, exclude []*model.FrameItem) bool {
	if len(exclude) == 0 {
		return false
	}

	for _, exc := range exclude {

		if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID() == plutusItem.PlutusItem(exc.GetBizItem().Pandora).IndexAd.GetProductUUID() {
			return true
		}

		if item.GetBizItem().CreativeID == exc.GetBizItem().CreativeID {
			return true
		}
	}

	return false
}
