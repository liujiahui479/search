package emptyfilter

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type EmptyFilter struct{}

func (e EmptyFilter) ProcessFilter(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	return items, nil
}
