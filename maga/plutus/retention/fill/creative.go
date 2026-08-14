package fill

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type CreativeFill struct {
	CreativeKV *creativedb.RedisKV `inject:"creativeKV"`
}

func (cf *CreativeFill) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		creative, _ := cf.CreativeKV.Preview(ctx, item.GetBizItem().CreativeID)
		if creative == nil {
			continue
		}
		plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo = creative
	}
	return nil
}
