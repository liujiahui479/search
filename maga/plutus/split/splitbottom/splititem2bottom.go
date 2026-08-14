package splitbottom

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/split"
)

type SplitItem2BottomLogic struct {
	*split.Logger
}

func (p *SplitItem2BottomLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = split.NewLogger(name, config)
	p.LogFunc = p.split
	return p, nil
}

func (p *SplitItem2BottomLogic) split(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error) {
	baseItems := make([]*model.FrameItem, 0, len(items))
	bottomItems := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Bottom {
			bottomItems = append(bottomItems, item)
		} else {
			baseItems = append(baseItems, item)
		}
	}
	return [][]*model.FrameItem{baseItems, bottomItems, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsRecall}, nil
}
