package billing

import (
	"context"
	"fmt"
	"math/rand"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/zonedb"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type PlantTreeAuction struct {
	*model.FrameSortLogic

	ZoneKV db.KV[int64, *zonedb.Zone] `inject:"zoneKV"`

	AdvertiserWhitelist []int64 `option:"advertiserWhitelist"`
}

func NewPlantTreeAuction(name string, config map[string]string, zoneKV db.KV[int64, *zonedb.Zone], advertisers []int64) *PlantTreeAuction {
	l := &PlantTreeAuction{
		FrameSortLogic:      model.NewFrameSortLogic(name, config),
		ZoneKV:              zoneKV,
		AdvertiserWhitelist: advertisers,
	}
	l.SortFunc = l.bizMapping
	return l
}

func (b *PlantTreeAuction) InitLogic(name string, config map[string]string) (any, error) {
	b.FrameSortLogic = model.NewFrameSortLogic(name, config)
	b.SortFunc = b.bizMapping
	return b, nil
}

const platTreeItem = "plantTreeItem"

func (b *PlantTreeAuction) bizMapping(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	var minBidPrice float64 = minCpcBidPrice

	zone, err := b.ZoneKV.Get(ctx, ctx2.GetBizContext().ZoneID)
	if err != nil {
		log.Errorf(ctx, "get zone %d: %v", ctx2.GetBizContext().ZoneID, err)
	} else {

		minBidPrice = zone.CPCBidFloor
	}

	var plantTreeItems []*model.FrameItem
	for i, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bill := bizItem.GetBill()

		if !bizItem.GetBusiness().IsPlantTree {
			continue
		}

		if i == len(items)-1 {
			bill.Cost = minBidPrice
			plantTreeItems = append(plantTreeItems, item)
			continue
		}

		curBidPrice := bill.PremiumBidPrice
		curPCTR := bizItem.Prediction.Ctr
		if curPCTR <= 0 {
			bill.Cost = minBidPrice
			statsd.Increment(fmt.Sprintf(statsdSearchBillingErr, "zero"))
			plantTreeItems = append(plantTreeItems, item)
			continue
		}

		nextIndex := slices.IndexFunc(items[i+1:], func(v *model.FrameItem) bool {
			return !zplusItem.ZplusItem3(v).GetBusiness().IsPlantTree
		})

		if nextIndex == -1 {
			bill.Cost = minBidPrice
			plantTreeItems = append(plantTreeItems, item)
			continue
		}
		nextItem := zplusItem.ZplusItem3(items[i+nextIndex+1])

		if slices.Contains(b.AdvertiserWhitelist, bizItem.Promotion.AdvertiserID) {
			index := slices.IndexFunc(items[i+1:], func(v *model.FrameItem) bool {
				next := zplusItem.ZplusItem3(v)
				return next.Promotion.AdvertiserID != bizItem.Promotion.AdvertiserID && !next.GetBusiness().IsPlantTree
			})

			if index == -1 {
				bill.Cost = minBidPrice
				plantTreeItems = append(plantTreeItems, item)
				continue
			}

			nextItem = zplusItem.ZplusItem3(items[i+index+1])
		}

		secondPrice := nextItem.GetRanking().PremiumECPM / curPCTR
		secondPrice = min(curBidPrice, secondPrice)

		//nolint:mnd // 根据计费比，计算搜索伪二价
		random := float64(rand.Intn(21))/1000 - randomFactor
		randomSecondPrice := curBidPrice * (fixedFactor + random)

		cost := max(secondPrice, randomSecondPrice)

		bill.BidPrice = bill.PremiumBidPrice
		cost *= bizItem.GetRanking().AlgFactor.CostFactor

		if cost > curBidPrice {
			cost = curBidPrice

		}

		if !bizItem.GetBill().OcpcSecondStage {
			cost = max(cost, minBidPrice)
		}

		bill.Cost = cost
		plantTreeItems = append(plantTreeItems, item)
	}

	if len(plantTreeItems) == 0 {
		return items, nil
	}

	ctx2.DataMap().SetMap(ctx, platTreeItem, plantTreeItems)

	out := make([]*model.FrameItem, 0, len(items)-len(plantTreeItems))
	for _, it := range items {
		if !zplusItem.ZplusItem3(it).GetBusiness().IsPlantTree {
			out = append(out, it)
		}
	}
	return out, nil
}
