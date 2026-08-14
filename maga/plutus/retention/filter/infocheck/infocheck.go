package infocheck

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type InfoCheckFilter struct{}

func (f *InfoCheckFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandora := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if pandora.IndexAd == nil || pandora.CreativeInfo == nil {
			continue
		}
		if pandora.Retention.Config == nil {
			continue
		}
		if pandora.Retention.Config.CostBearer == xgconfig.CostBearerCustomer {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}
