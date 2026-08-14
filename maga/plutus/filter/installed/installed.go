package installed

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type InstalledFilter struct {
	XGConfig *xgconfig.XGConfig `inject:"xg_config"`
	Ray      *tokendb.MysqlKV   `inject:"tokenKV"`
}

func (f *InstalledFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	convlList := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ConvList
	if len(convlList) == 0 {
		return items, nil
	}
	notConvFilter := f.Ray.NotConvFilter()

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if slices.Contains(notConvFilter, item.GetBizItem().UserID) {
			results = append(results, item)
			continue
		}
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetOcpcGoal() != 1 {
			results = append(results, item)
			continue
		}
		productUUID := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
		if item.GetBizItem().BidType != plutusModel.BidTypeOCPC && item.GetBizItem().BidType != plutusModel.BidTypeOCPM {
			results = append(results, item)
			continue
		}

		if f.XGConfig.DRetentionConfig()[productUUID] != nil {
			results = append(results, item)
			continue
		}

		list := convlList[plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetOcpcGoal()]

		if slices.Contains(list, productUUID) {
			continue
		}

		results = append(results, item)
	}
	return results, nil
}
