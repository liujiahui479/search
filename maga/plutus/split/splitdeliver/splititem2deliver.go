package splitdeliver

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/split"
)

// @TYPE: split
type SplitItem2Deliver struct {
	*split.Logger
}

func (p *SplitItem2Deliver) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = split.NewLogger(name, config)
	p.LogFunc = p.split
	return p, nil
}

func (p *SplitItem2Deliver) split(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error) {
	return [][]*model.FrameItem{items, p.filterDeliverd(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsPredeliver, items)}, nil
}

func (p *SplitItem2Deliver) filterDeliverd(attrs []*model.FrameItem, deliverd []*model.FrameItem) []*model.FrameItem {
	ret := make([]*model.FrameItem, 0, len(attrs))
	for _, attr := range attrs {
		find := false
		for _, d := range deliverd {
			if attr.GetBizItem().UserID == d.GetBizItem().UserID {
				find = true
				break
			}
		}
		if !find {
			ret = append(ret, attr)
		}
	}
	return ret
}
