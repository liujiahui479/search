package billing

import (
	"context"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/zonedb"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type FirstPriceAuction struct {
	*model.FrameSortLogic

	ZoneKV db.KV[int64, *zonedb.Zone] `inject:"zoneKV"`

	supportedWeightedZoneIds []int64
}

func NewFirstPriceAuction(name string, config map[string]string, zoneKV db.KV[int64, *zonedb.Zone]) *FirstPriceAuction {
	l := &FirstPriceAuction{
		FrameSortLogic: model.NewFrameSortLogic(name, config),
		ZoneKV:         zoneKV,
		supportedWeightedZoneIds: []int64{
			zone.AdZoneTopstory,
			zone.AdZoneAnswer,
			zone.AdZoneSearch,
			zone.AdZoneArticle,
			zone.AdZoneTopStoryPC,
			zone.AdZoneTopStoryM,
			zone.AdZoneFollow,
		},
	}
	l.SortFunc = l.bizMapping
	return l
}

func (b *FirstPriceAuction) InitLogic(name string, config map[string]string) (any, error) {
	b.FrameSortLogic = model.NewFrameSortLogic(name, config)
	b.SortFunc = b.bizMapping
	b.supportedWeightedZoneIds = []int64{
		zone.AdZoneTopstory,
		zone.AdZoneAnswer,
		zone.AdZoneSearch,
		zone.AdZoneArticle,
		zone.AdZoneTopStoryPC,
		zone.AdZoneTopStoryM,
		zone.AdZoneFollow,
	}
	return b, nil
}

func (b *FirstPriceAuction) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	var minBidPrice float64 = minCpcBidPrice
	bizContext := zplusContext.ZplusContext3(requestCtx)
	zone, err := b.ZoneKV.Get(ctx, requestCtx.GetBizContext().ZoneID)
	if err != nil {
		log.Errorf(ctx, "get zone %d: %v", requestCtx.GetBizContext().ZoneID, err)
	} else {

		minBidPrice = zone.CPCBidFloor
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bidPrice := bizItem.GetBill().BidPrice

		cost := bidPrice

		if slices.Contains(b.supportedWeightedZoneIds, requestCtx.GetBizContext().ZoneID) && bizItem.GetRanking().AlgFactor.CostFactor != 0 {
			cost *= bizItem.GetRanking().AlgFactor.CostFactor
			cost = min(cost, bidPrice)
		}

		if !bizContext.NatureRecall.IsNatureRecall && bizItem.GetBill().OcpcSecondStage {
			cost = max(cost, minOcpcBidPrice)
		} else {
			cost = max(cost, minBidPrice)
		}

		bizItem.GetBill().Cost = cost
	}

	return items, nil
}
