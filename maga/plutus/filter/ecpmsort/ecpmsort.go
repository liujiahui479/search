package ecpmsort

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type ECPMSort struct{}

func (e ECPMSort) ProcessFilter(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	e.sortByECPM(items)
	return items, nil
}

func (e ECPMSort) sortByECPM(items []*model.FrameItem) {
	sort.Slice(items, func(i, j int) bool {
		pandoraItemI := plutusItem.PlutusItem(items[i].GetBizItem().Pandora)
		pandoraItemJ := plutusItem.PlutusItem(items[j].GetBizItem().Pandora)
		return pandoraItemI.EcpmScore > pandoraItemJ.EcpmScore
	})
}
