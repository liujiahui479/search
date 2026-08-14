package bid

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	bussinessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	BiddingType = "exp"
)

type BidLogic struct {
	*mapping.Paginator
}

func New(name string, config map[string]string) *BidLogic {
	res := &BidLogic{
		Paginator: mapping.NewPaginator(name, config),
	}
	res.Func = res.getBidPrice
	return res
}

func (r *BidLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getBidPrice
	return r, nil
}

func (r *BidLogic) getBidPrice(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	targetingWeight := r.getTargetingWeight()
	var ecpmZeroCount int64 = 0

	zone := requestCtx.GetBizContext().ZoneID
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		pt := bizItem.Promotion
		bill := bizItem.GetBill()

		bidPrice := max(pt.BidPrice, pt.SearchBidPrice)

		orderType := r.checkOrderType(bizItem, bidPrice)

		productType := bizItem.ProductType

		switch orderType {
		case promotion.SearchAdvertiseTypeOCPC:
			bidPrice = bill.OcpcBid
		case promotion.SearchAdvertiseTypeOcpcUniversal:
			bidPrice = bill.OcpcBid
			productType = promotion.ZPlusProductTypeSearchOcpcUniversal
		}

		if bill.OcpcSecondStage && bidPrice == 0 {
			statsd.Increment(fmt.Sprintf("zplus_engine.ocpc_zero_bid.order_type.%d.count", orderType))
		}

		if bizItem.GetBusiness().SearchMatchKeyword != nil && bizItem.GetBusiness().SearchMatchKeyword.GetPrice() > 0 {

			orderType = r.checkSearchKeywordOrderType(orderType)
			bidPrice = float64(bizItem.GetBusiness().SearchMatchKeyword.GetPrice())
			productType = promotion.ZPlusProductTypeSearchKeyword

			statsd.Increment(fmt.Sprintf(statsdCreativeUseKeywordPrice, item.GetBizItem().CreativeID))
		}

		if productType == 0 && pt.EcpcStatus > 0 {
			bidPrice *= bizItem.GetRanking().AlgFactor.Ecpc
		}

		statsd.Increment(fmt.Sprintf(statsdSearchCreativeAdvertiserType, orderType, item.GetBizItem().CreativeID))

		var base float64 = 100
		if b, ok := pt.BidFactors[zone]; ok {
			bidPrice = float64(b.Factor) * bidPrice / base
		}

		ecpm := bidPrice * bizItem.Prediction.Ctr * bizItem.GetRanking().AlgFactor.WeightCoef

		bizItem.GetRanking().ECPMExp = ecpm

		if bidPrice != 0 && ecpm == 0 {
			ecpmZeroCount += 1
		}

		if bizItem.GetBusiness().DeliverLogInfo.BreakTime == 1 {
			ecpm *= targetingWeight
		}

		statsd.Increment(fmt.Sprintf(statBidType, "zplus_product", productType))
		statsd.Increment(fmt.Sprintf(statBidType, "search_ad_type", orderType))

		bizItem.GetRanking().ECPM = ecpm

		bill.BidPrice = bidPrice
		bill.SearchAdvertiseType = orderType
		bizItem.ProductType = productType
	}

	statsd.Count(fmt.Sprintf(statsdAbnormalCount, "ecpm", "zero"), ecpmZeroCount)

	return items, nil
}

func (r *BidLogic) checkOrderType(item *item.Item, cpcBidPrice float64) int8 {

	bill := item.GetBill()

	if bill.EnableSearchUniversalOcpc {

		if r.isOcpcUniversal(cpcBidPrice, bill.OcpcBid) {
			return promotion.SearchAdvertiseTypeOcpcUniversal
		}

		bill.OcpcSecondStage = false
		bill.OcpcConvPirce = 0
		return promotion.SearchAdvertiseTypeCPC
	}

	if r.checkOcpc(item) {
		return promotion.SearchAdvertiseTypeOCPC
	}

	return promotion.SearchAdvertiseTypeCPC
}

func (r *BidLogic) isOcpcUniversal(cpcBidPrice, ocpcBidPrice float64) bool {
	if ocpcBidPrice == 0 {
		return false
	}
	return ocpcBidPrice >= cpcBidPrice
}

func (r *BidLogic) checkSearchKeywordOrderType(orderType int8) int8 {

	switch orderType {

	case promotion.SearchAdvertiseTypeOcpcUniversal:
		return promotion.SearchAdvertiseTypeOcpcUnSwCPC

	case promotion.SearchAdvertiseTypeOCPC:
		return promotion.SearchAdvertiseTypeOcpcSwCPC

	default:
		return promotion.SearchAdvertiseTypeCPC
	}
}

func (r *BidLogic) checkOcpc(item *item.Item) (isOpcpc bool) {
	pt := item.Promotion
	bill := item.GetBill()
	return pt.SearchCostType == promotion.CostTypeOCPX &&
		bill.OcpcSecondStage &&
		bill.OcpcBid > 0 &&
		pt.SearchOcpxGoal == int64(bussinessAd.OcpxGoalEnum_PLUGIN_CLICK)
}

func (r *BidLogic) getTargetingWeight() float64 {
	weightString := config.GetStringByNamespace(application, targetWeight, "1")
	if weightString == "" {
		return 1
	}
	weight, err := strconv.ParseFloat(weightString, 64)
	if err != nil {
		return 1
	}
	return weight
}
