package child

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type ChildCreativeFilter struct {
}

func (cf *ChildCreativeFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.ParentID == 0 {
			result = append(result, item)
		}
	}
	return result, nil
}
