package relationfilter

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type RelationFilter struct {
}

const searchRelationThreshold = 0.33

func (f *RelationFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppSearchPage {
		return items, nil
	}
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).RelationScore < searchRelationThreshold {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}
