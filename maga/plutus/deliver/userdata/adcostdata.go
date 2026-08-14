package userdata

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: mapping
type AdCostData struct {
	AdCostDataKV *userdatadb.AdRedisKV `inject:"adCost"`
}

func (a *AdCostData) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		if item.GetBizItem().BidType != plutusModel.BidTypeOCPM {
			continue
		}
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if pandoraItem.Deliver.UserDeliverConf == nil {
			continue
		}
		if pandoraItem.Deliver.UserDeliverConf.ADSmooth != 1 {
			continue
		}
		conv := "install"
		if pandoraItem.Deliver.UserDeliverConf.Conv != "" {
			conv = pandoraItem.Deliver.UserDeliverConf.Conv
		}
		pandoraItem.Deliver.AdCostData = a.AdCostDataKV.Get(ctx, item.GetBizItem().AdID, conv)
	}
	return nil
}
