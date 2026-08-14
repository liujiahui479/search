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

type SecondPriceAuction struct {
	*model.FrameSortLogic

	ZoneKV db.KV[int64, *zonedb.Zone] `inject:"zoneKV"`

	AdvertiserWhitelist []int64 `option:"advertiserWhitelist"`
}

func NewSecondPriceAuction(name string, config map[string]string, zoneKV db.KV[int64, *zonedb.Zone], advertisers []int64) *SecondPriceAuction {
	l := &SecondPriceAuction{
		FrameSortLogic:      model.NewFrameSortLogic(name, config),
		ZoneKV:              zoneKV,
		AdvertiserWhitelist: advertisers,
	}
	l.SortFunc = l.bizMapping
	return l
}

func (b *SecondPriceAuction) InitLogic(name string, config map[string]string) (any, error) {
	b.FrameSortLogic = model.NewFrameSortLogic(name, config)
	b.SortFunc = b.bizMapping
	return b, nil
}

const (
	minCpcBidPrice  = 35
	minOcpcBidPrice = 25
)

const (
	randomFactor = 0.01
	fixedFactor  = 1 - randomFactor
)

const (
	statsdSearchBillingErr        = "zplus_engine.search.billing.%s.err.count"
	StatsdSearchBillingBid string = "zplus_engine.search.billing.bid.count"
)

func (b *SecondPriceAuction) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	var minBidPrice float64 = minCpcBidPrice

	zone, err := b.ZoneKV.Get(ctx, requestCtx.GetBizContext().ZoneID)
	if err != nil {
		log.Errorf(ctx, "get zone %d: %v", requestCtx.GetBizContext().ZoneID, err)
	} else {

		minBidPrice = zone.CPCBidFloor
	}

	for i, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bill := bizItem.GetBill()

		if i == len(items)-1 {
			bill.Cost = minBidPrice
			break
		}

		curBidPrice := bill.BidPrice
		curPCTR := bizItem.Prediction.Ctr
		if curPCTR <= 0 {
			bill.Cost = minBidPrice
			statsd.Increment(fmt.Sprintf(statsdSearchBillingErr, "zero"))
			continue
		}

		nextItem := zplusItem.ZplusItem3(items[i+1])

		if slices.Contains(b.AdvertiserWhitelist, bizItem.Promotion.AdvertiserID) {
			index := slices.IndexFunc(items[i+1:], func(v *model.FrameItem) bool {
				return zplusItem.ZplusItem3(v).Promotion.AdvertiserID != bizItem.Promotion.AdvertiserID
			})

			if index == -1 {
				bill.Cost = minBidPrice
				continue
			}

			nextItem = zplusItem.ZplusItem3(items[i+index+1])
		}

		nextBidPrice := nextItem.GetBill().BidPrice
		nextPCTR := nextItem.Prediction.Ctr

		secondPrice := nextBidPrice * nextPCTR / curPCTR
		secondPrice = min(curBidPrice, secondPrice)

		//nolint:mnd // 根据计费比，计算搜索伪二价
		random := float64(rand.Intn(21))/1000 - randomFactor
		randomSecondPrice := curBidPrice * (fixedFactor + random)

		cost := max(secondPrice, randomSecondPrice)

		cost *= bizItem.GetRanking().AlgFactor.CostFactor

		if cost > curBidPrice {
			cost = curBidPrice
			statsd.Increment(StatsdSearchBillingBid)
		}

		if !bizItem.GetBill().OcpcSecondStage {
			cost = max(cost, minBidPrice)
		}

		bill.Cost = cost
	}

	if obj, ok := requestCtx.DataMap().GetMap(ctx, platTreeItem); ok {
		if plantTreeItems, ok := obj.([]*model.FrameItem); ok {
			return append(plantTreeItems, items...), nil
		}
	}

	return items, nil
}
