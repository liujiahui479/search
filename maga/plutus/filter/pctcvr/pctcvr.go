package pctcvr

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type PctcvrFilter struct {
	Threshold float64          `config:"threshold"`
	Ray       *tokendb.MysqlKV `inject:"tokenKV"`
}

func (f *PctcvrFilter) ProcessFilter(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if f.Threshold <= 0 {
		return items, nil
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed {
		return items, nil
	}
	res := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.Ray.NotPCTCVR(item.GetBizItem().UserID) {
			res = append(res, item)
			continue
		}

		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if !f.isOCPMDownload(item.GetBizItem().BidType, pandoraItem.IndexAd.GetTargetType()) {
			res = append(res, item)
			continue
		}
		if pandoraItem.RankConvRate > 0 && pandoraItem.RankConvRate < f.Threshold {
			continue
		}
		res = append(res, item)
	}
	return res, nil
}

func (f *PctcvrFilter) isOCPMDownload(bidType int64, targetType string) bool {
	return bidType == plutusModel.BidTypeOCPM &&
		slices.Contains([]string{creativedb.TargetTypeAndroid, creativedb.TargetTypeIOS}, targetType)
}
