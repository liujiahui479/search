package cmstyb

import (
	"context"
	"math"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	businessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	defaultMinBidPrice = 1.0
)

type CmstYbLogic struct{}

func (l *CmstYbLogic) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	zoneID := requestCtx.GetBizContext().ZoneID

	for _, frameItem := range items {
		item := zplusItem.ZplusItem3(frameItem)
		if item == nil || item.Promotion == nil || item.Ranking == nil || item.Bill == nil {
			continue
		}
		if item.Ranking.AlgFactor == nil {
			item.Ranking.AlgFactor = &zplusItem.AlgFactor{}
		}

		switch {
		case item.Promotion.GetCostTypeByZoneID(zoneID) == promotion.CostTypeNobid:
			l.calNobidPrice(zoneID, item)
		case item.GetBill().OcpcSecondStage || l.isOcpcSecondByZone(zoneID, item.Promotion):
			l.calOcpcPrice(zoneID, item)
		}
	}

	return nil
}

func (l *CmstYbLogic) calOcpcPrice(zoneID int64, item *zplusItem.Item) {
	ocpxPrice := l.getOcpxPrice(zoneID, item.Promotion)
	if ocpxPrice <= 0 {
		return
	}

	cvr := l.getPredictCvr(zoneID, item)
	clickBidPrice := ocpxPrice * cvr
	bidPrice := clickBidPrice * l.getBudgetFactor(item.GetRanking().AlgFactor)
	if item.Prediction.BidWeight > 0 {
		bidPrice *= item.Prediction.BidWeight
	}
	if item.Promotion.BootID != 0 && item.GetRanking().AlgFactor.BootFactor >= 1 {
		bidPrice *= item.GetRanking().AlgFactor.BootFactor
	}

	bidPrice = math.Max(bidPrice, defaultMinBidPrice)
	bill := item.GetBill()
	bill.OcpcSecondStage = true
	if bill.OcpcConvPirce <= 0 {
		bill.OcpcConvPirce = ocpxPrice
	}
	bill.OcpcBid = bidPrice
	bill.BidPrice = bidPrice
	bill.ClBid = clickBidPrice
	bill.OcpcResult = &zplusItem.OcpcPredictResult{BidPrice: bidPrice}
}

func (l *CmstYbLogic) calNobidPrice(zoneID int64, item *zplusItem.Item) {
	ocpxPrice := l.getOcpxPrice(zoneID, item.Promotion)
	if ocpxPrice <= 0 {
		return
	}

	cvr := l.getPredictCvr(zoneID, item)
	bill := item.GetBill()
	bill.ClBid = ocpxPrice * cvr
	if item.Promotion.GetOcpxGoal(zoneID) == int64(businessAd.OcpxGoalEnum_PLUGIN_CLICK) {
		bidPrice := ocpxPrice * cvr * l.getBudgetFactor(item.GetRanking().AlgFactor)
		bill.OcpcBid = math.Round(bidPrice)
		bill.BidPrice = bill.OcpcBid
	}
	bill.OcpcResult = &zplusItem.OcpcPredictResult{BidPrice: ocpxPrice}
}

func (l *CmstYbLogic) getPredictCvr(zoneID int64, item *zplusItem.Item) float64 {
	switch item.Promotion.GetOcpxGoal(zoneID) {
	case int64(businessAd.OcpxGoalEnum_DEFAULT),
		int64(businessAd.OcpxGoalEnum_PLUGIN_CLICK),
		int64(businessAd.OcpxGoalEnum_VALID_VIEW),
		int64(businessAd.OcpxGoalEnum_INTERACTIVE):
		return item.Prediction.Cvr
	default:
		return item.Prediction.DeepCvr
	}
}

func (l *CmstYbLogic) getBudgetFactor(factor *zplusItem.AlgFactor) float64 {
	if factor != nil && factor.OcpcBf > 0 {
		return factor.OcpcBf
	}
	return 1
}

func (l *CmstYbLogic) getOcpxPrice(zoneID int64, pt *promotion.Promotion) float64 {
	if zoneID == zone.AdZoneSearch && pt.SearchOcpxPrice > 0 {
		return pt.SearchOcpxPrice
	}
	return pt.OcpxPrice
}

func (l *CmstYbLogic) isOcpcSecondByZone(zoneID int64, pt *promotion.Promotion) bool {
	if zoneID == zone.AdZoneSearch {
		return pt.IsSearchOcpcSecond()
	}
	return pt.IsOcpcSecond()
}
