package posprice

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type PosPrice struct {
	Ray *tokendb.MysqlKV `inject:"tokenKV"`
}

func (pp *PosPrice) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return nil
	}

	posPrice := pp.Ray.PosPrice()
	thirdZoneID, err := strconv.ParseInt(requestCtx.GetBizContext().ThirdZoneID, 10, 64)
	if err != nil {
		log.Errorf(ctx, "posprice parse thirdZoneID error: %s", err.Error())
		return nil
	}

	ecpm, ok := posPrice[thirdZoneID]
	if !ok || ecpm <= 0 {
		return nil
	}
	for _, item := range items {
		pp.computeEcpmPrice(item, ecpm)
	}

	return nil
}

func (pp *PosPrice) computeEcpmPrice(item *model.FrameItem, ecpm float64) {
	bizItem := item.GetBizItem()
	pandoraItem := plutusItem.PlutusItem(bizItem.Pandora)
	if bizItem.BidType != plutusModel.BidTypeOCPM {
		return
	}
	pandoraItem.RankFactor.RankECPM = pandoraItem.EcpmScore
	pandoraItem.EcpmScore = ecpm
	pandoraItem.Price = ecpm / plutusModel.AdCpmBaseUnit
}
