package bidding

import (
	"context"
	"math/rand"
	"runtime/debug"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/bidlosscachedb"
)

// @TYPE: filter
type Bidding struct {
	*model.FrameFilterLogic
	BidLossCacheKV *bidlosscachedb.RedisKV `inject:"bid_loss_cache_kv"`

	blcExpMinutes *map[string]int64
	blcDspIDs     *[]int64
}

func (b *Bidding) InitLogic(name string, config map[string]string) (any, error) {
	b.FrameFilterLogic = model.NewFrameFilterLogic(name, config)
	b.FilterFunc = b.Bidding

	if b.BidLossCacheKV != nil {
		if err := apollo.Monitoring("application", "ADX_BID_LOSS_CACHE_EXP_CONFIG",
			apollo.ParseAsJSON[map[string]int64], &b.blcExpMinutes); err != nil {
			log.Errorf(context.Background(), "Bidding monitoring blcExpMinutes: %v", err)
		}
		if err := apollo.Monitoring("application", "ADX_BID_LOSS_CACHE_DSP_IDS",
			apollo.ParseAsJSON[[]int64], &b.blcDspIDs); err != nil {
			log.Errorf(context.Background(), "Bidding monitoring blcDspIDs: %v", err)
		}
	}
	return b, nil
}

func (b *Bidding) Bidding(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "bidding panic: %v %s", r, debug.Stack())
		}
	}()
	if len(items) == 0 {
		return items, nil
	}
	modelCtx := requestCtx.GetBizContext()
	if adxModel.IsLaunchPrefetch(modelCtx.ZoneID, modelCtx.Prefetch) {
		return items, nil
	}

	needAdCount := adxModel.AdCount(modelCtx.ZoneID, modelCtx.AdSlotPositions)

	if b.isHomeAdjoin(items, modelCtx.ZoneID) {
		if adxContext.AdxContext(requestCtx.GetBizContext().Pandora).TopStoryExp {
			return b.homeAdjoinResults(items, needAdCount), nil
		} else {
			return items[0:1], nil
		}
	}
	results := make([]*model.FrameItem, 0, needAdCount)
	for index, item := range items {
		if len(results) >= needAdCount {
			break
		}
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		if pandoraItem.Priority > adxorder.PriorityForBidding {
			results = append(results, item)
			continue
		}
		if pandoraItem.Priority == adxorder.PriorityForBidding {
			var nextItem *adxItem.Item
			var err error
			if index+1 < len(items) {
				nextItem = adxItem.AdxItem(items[index+1].GetBizItem().Pandora)
			}
			pandoraItem, err = b.biddingPriorityItem(ctx, pandoraItem, nextItem)
			if err != nil {
				log.Errorf(context.Background(), "biddingPriorityItem error: %s", err)
				continue
			}
			results = append(results, item)
			pandoraItem.WinnerStatus = bidStatusWin
			continue
		}
		results = append(results, item)
	}
	if adxContext.AdxContext(requestCtx.GetBizContext().Pandora).TopStoryExp {
		results = b.adjustFeedZplusResults(results, items, needAdCount)
	}
	b.writeBidLossCache(requestCtx, user, items)
	b.bidLog(ctx, requestCtx, user, items)
	return results, nil
}

func (b *Bidding) biddingPriorityItem(ctx context.Context, item *adxItem.Item, nextItem *adxItem.Item) (*adxItem.Item, error) {
	if item.SaleType != adxorder.SaleTypeRTB {
		return item, nil
	}
	winPrice := b.computeSecondPrice(item, nextItem)
	item, err := b.replaceWinnerMacro(ctx, item, winPrice)
	if err != nil {
		return item, err
	}
	item.WinPrice = winPrice
	return item, nil
}

func (b *Bidding) computeSecondPrice(item *adxItem.Item, nextItem *adxItem.Item) int64 {
	if nextItem != nil && nextItem.Priority != adxorder.PriorityForBidding {
		nextItem = nil
	}
	secondPrice := item.GetBidPrice()
	switch item.AdxOrder.CostType {
	case adxorder.CostTypeGFP:
		secondPrice = item.GetBidPrice()
	case adxorder.CostTypeRandomGSP:
		secondPrice = b.computeRandPrice(item.GetBidPrice())
	case adxorder.CostTypeGSP:

		if nextItem != nil && item.GetBidPrice() != nextItem.GetBidPrice() {
			secondPrice = nextItem.GetBidPrice() + 1
		} else if nextItem == nil && item.PartyID == adxdsp.DspIDYouLianghui {
			secondPrice = b.computeRandPrice(item.GetBidPrice())
		}
	}
	return secondPrice
}

func (b *Bidding) isBrandItem(item *model.FrameItem) bool {
	return adxItem.AdxItem(item.GetBizItem().Pandora).BusinessUnit == assigner_engine_thrift.BusinessUnit_Brand
}

func (b *Bidding) isHomeAdjoin(items []*model.FrameItem, adZoneID int64) bool {
	if len(items) == 1 || adZoneID != int64(adzone.AdZoneID_ADZONE_APP_FEED) {
		return false
	}
	return b.isBrandItem(items[0])
}

func (b *Bidding) homeAdjoinResults(items []*model.FrameItem, needAdCount int) []*model.FrameItem {
	results := make([]*model.FrameItem, 0, needAdCount)
	for _, item := range items {
		if len(results) >= needAdCount {
			break
		}
		if b.isBrandItem(item) || b.isZplusItem(item) {
			results = append(results, item)
		}
	}
	return results
}

func (b *Bidding) computeRandPrice(price int64) int64 {
	return (rand.Int63n(4) + 95) * price / 100
}
