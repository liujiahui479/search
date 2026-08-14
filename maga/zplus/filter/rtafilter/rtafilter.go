package rtafilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RtaFilter struct{}

func (f *RtaFilter) ProcessFilter(
	_ context.Context,
	_ *model.FrameRequestContext,
	_ *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if zplusItem.ZplusItem3(item).ShouldDeliverByRta() {
			ret = append(ret, item)
		}
	}
	return ret, nil
}
