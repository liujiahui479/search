package black

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func (b *BlackFilterLogic) checkAdvertiser(ctx context.Context, brq *BlackRequestParam, item *model.FrameItem) bool {
	return !slices.Contains(brq.AdvertiserBlack, item.GetBizItem().UserID)
}
