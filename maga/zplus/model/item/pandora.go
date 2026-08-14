package item

import "git.in.zhihu.com/ad-engine/tower/maga/model"

func ZplusItem2(pandora any) *Item {
	return pandora.(*Item)
}

func ZplusItem3(item *model.FrameItem) *Item {
	return ZplusItem2(item.GetBizItem().Pandora)
}
