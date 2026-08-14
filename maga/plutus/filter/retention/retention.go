package retention

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type RetentionFilter struct {
}

func (rf *RetentionFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RankMark {
		return items, nil
	}

	retentionItems := make([]*model.FrameItem, 0, len(items))
	newInstallItems := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark {
			retentionItems = append(retentionItems, item)
		}
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).NewInstallRetarget.Mark {
			newInstallItems = append(newInstallItems, item)
		}
	}
	if len(newInstallItems) > 0 {
		return newInstallItems, nil
	}

	if len(retentionItems) > 0 {
		return retentionItems, nil
	}
	return items, nil
}
