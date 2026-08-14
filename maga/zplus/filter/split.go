package filter

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

func SplitItemsByPlatTree(items []*model.FrameItem) (platTreeItems, otherItems []*model.FrameItem) {
	platTreeItems = make([]*model.FrameItem, 0, len(items))
	otherItems = make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		if zplusItem.ZplusItem2(item.GetBizItem().Pandora).GetBusiness().IsPlantTree {
			platTreeItems = append(platTreeItems, item)
		} else {
			otherItems = append(otherItems, item)
		}
	}

	return
}
