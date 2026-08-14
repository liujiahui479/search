package item

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func PlutusItem(pandora any) *Item {
	return pandora.(*Item)
}

func GetPlutusItem(item *model.FrameItem) *Item {
	return PlutusItem(item.GetBizItem().Pandora)
}
