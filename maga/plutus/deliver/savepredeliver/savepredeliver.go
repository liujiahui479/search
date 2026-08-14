package savepredeliver

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

// @TYPE: mapping
type SavePredeliver struct {
}

func (*SavePredeliver) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsPredeliver = items
	return nil
}
