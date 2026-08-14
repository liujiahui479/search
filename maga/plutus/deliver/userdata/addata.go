package userdata

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverdb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"github.com/chenyanchen/db"
)

// @TYPE: mapping
type DeliverAdData struct {
	*model.FrameMappingLogic

	DeliverAdDataKV db.KV[deliverdb.AdDataDBKey, *deliverdb.AdData] `inject:"deliver_ad_data"`
}

func (dad *DeliverAdData) InitLogic(name string, config map[string]string) (any, error) {
	dad.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	dad.MappingFunc = dad.mapping
	return dad, nil
}

func (dad *DeliverAdData) mapping(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	ctx := context.Background()
	for _, item := range items {
		plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.AdData, _ = dad.DeliverAdDataKV.Get(ctx, deliverdb.AdDataDBKey{
			Zone: requestCtx.GetBizContext().ZoneID,
			AdID: item.GetBizItem().AdID,
		})
	}
	return nil
}
