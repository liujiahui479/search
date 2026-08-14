package bid

import (
	"context"
	"math"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	defaultPctcvrABFactor   = 1.0
	defaultPctcvrDataFactor = 100.0
	defaultBonusFactor      = 1.0
	factorThresholdBoot     = 1.0

	ZPlusProductTypeNormal = 0
)

// @TYPE: feature_builder
type FeedSCalEcpm struct {
	PctcvrABFactor   float64 `config:"pctcvrABFactor"`
	PctcvrDataFactor float64 `config:"pctcvrDataFactor"`
	BonusABFactor    float64 `config:"bonusABFactor"`
	BonusDataFactor  float64 `config:"bonusDataFactor"`
}

func (l *FeedSCalEcpm) Load(_ context.Context, _ string, _ map[string]string) error {
	if l.PctcvrABFactor <= 0 {
		l.PctcvrABFactor = defaultPctcvrABFactor
	}
	if l.PctcvrDataFactor <= 0 {
		l.PctcvrDataFactor = defaultPctcvrDataFactor
	}
	if l.BonusABFactor <= 0 {
		l.BonusABFactor = defaultBonusFactor
	}
	if l.BonusDataFactor <= 0 {
		l.BonusDataFactor = defaultBonusFactor
	}
	return nil
}

func (l *FeedSCalEcpm) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, frameItem := range items {
		bizItem := zplusItem.ZplusItem3(frameItem)
		if bizItem == nil || bizItem.Promotion == nil || bizItem.GetRanking().AlgFactor == nil || bizItem.GetBill() == nil {
			continue
		}

		if bizItem.GetBill().BidPrice <= 0 {
			bizItem.GetBill().BidPrice = bizItem.Promotion.GetCpcBidPriceByZoneID(zoneID)
		}
		originEcpm := l.calOriginEcpm(bizItem)
		bizItem.GetRanking().OriginEcpm = originEcpm
		l.refreshRankEcpm(bizItem)
	}

	sort.Slice(items, func(i, j int) bool {
		return zplusItem.ZplusItem3(items[i]).GetRanking().OriginEcpm > zplusItem.ZplusItem3(items[j]).GetRanking().OriginEcpm
	})

	for i, frameItem := range items {
		item := zplusItem.ZplusItem3(frameItem)
		if item == nil || item.Promotion == nil || item.GetRanking().AlgFactor == nil || item.GetBill() == nil {
			continue
		}

		productType := ZPlusProductTypeNormal
		bootFactor := item.GetRanking().AlgFactor.BootFactor
		if item.Promotion.IsBoot && bootFactor >= factorThresholdBoot {
			productType = promotion.ZPlusProductTypeBoot
			unBootECpm := item.GetRanking().OriginEcpm / bootFactor
			if i+1 >= len(items) || unBootECpm >= zplusItem.ZplusItem3(items[i+1]).GetRanking().OriginEcpm {
				productType = ZPlusProductTypeNormal
				if bootFactor > 0 {
					item.GetBill().BidPrice = item.GetBill().BidPrice / bootFactor
				}
				item.GetRanking().OriginEcpm = unBootECpm
			}
		}
		item.ProductType = productType
		l.refreshRankEcpm(item)
	}
	return nil
}

func (l *FeedSCalEcpm) calOriginEcpm(item *zplusItem.Item) float64 {
	weightCoef := item.GetRanking().AlgFactor.WeightCoef
	if weightCoef <= 0 {
		weightCoef = 1.0
	}

	originEcpm := item.GetBill().BidPrice * item.Prediction.Ctr * weightCoef
	if originEcpm < 0 {
		return 0
	}
	return originEcpm
}

func (l *FeedSCalEcpm) calRankEcpm(item *zplusItem.Item, originEcpm float64) float64 {
	return originEcpm
}

func (l *FeedSCalEcpm) refreshRankEcpm(item *zplusItem.Item) {
	rankEcpm := l.calRankEcpm(item, item.GetRanking().OriginEcpm)
	item.GetRanking().RankEcpm = rankEcpm
	item.GetRanking().DeliverEcpm = l.calDeliverEcpm(rankEcpm)
	item.GetRanking().ECPM = rankEcpm
}

func (l *FeedSCalEcpm) calDeliverEcpm(rankEcpm float64) float64 {
	return math.Max(rankEcpm, 0)
}

func (l *FeedSCalEcpm) calQualityBonus(item *zplusItem.Item) float64 {
	pred := item.Prediction
	return 20 * (20*pred.VoteUp + 22*pred.Share + 11.2*pred.Thank + 25*pred.Comment + 50*pred.Followee)
}
