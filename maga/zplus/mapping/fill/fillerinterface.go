package fill

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type FillerInterface interface {
	FillPromotionContents(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*promotion_deliver.PromotionContent
}
