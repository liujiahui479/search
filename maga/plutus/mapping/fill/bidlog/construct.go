package bidlog

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func (f *FillBidLogLogic) getActionType(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	if requestCtx.GetBizContext().Headers["baggage-flow-tag"] == "1" {
		return "ft_bid"
	}
	return "8"
}
