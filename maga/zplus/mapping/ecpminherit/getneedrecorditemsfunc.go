package ecpminherit

import (
	"github.com/duke-git/lancet/v2/slice"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type GetNeedInheritItemsFunc func(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*model.FrameItem

func SearchGetNeedInheritItemsFunc(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*model.FrameItem {

	if !zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.IsStrongDomainType() {
		return []*model.FrameItem{}
	}

	return slice.Filter(items, func(index int, item *model.FrameItem) bool {
		return !zplusItem.ZplusItem3(item).GetBusiness().IsPlantTree
	})
}
