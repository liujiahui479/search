package predict

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

// @TYPE: feature_builder
type AddPredictItemsLogic struct{}

func (l *AddPredictItemsLogic) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	zplusContext.ZplusContext3(requestCtx).AddPredictItems(items)
	return nil
}
