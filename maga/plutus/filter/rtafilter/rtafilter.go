package rtafilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"github.com/chenyanchen/db"
)

type RtaFilter struct {
	*filter.TelemetryFilter

	RtaKV       db.KV[int64, *rtadb.RTAInfo] `inject:"rtaKV"`
	MBThreshold float64                      `config:"mb_threshold"`
	TokenKV     *tokendb.MysqlKV             `inject:"tokenKV"`
}

func (f *RtaFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *RtaFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	rtaParam := &RtaParam{
		rtaResult:       plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenResults,
		notRtaCampaigns: plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NotRtaCampaigns,
		notBidCampaigns: plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NotBidCampaigns,
		strategySkus:    plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StrategySkus,
		strategyBids:    plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StrategyBids,
	}
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark &&
			plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Config.CostBearer != xgconfig.CostBearerCustomer {
			ret = append(ret, item)
			continue
		}

		info, _ := f.RtaKV.Get(ctx, item.GetBizItem().UserID)
		if f.checkItem(ctx, item, rtaParam, info) && f.checkRTABidWeight(ctx, requestCtx, item) && f.checkMB(requestCtx, item) {
			ret = append(ret, item)
		}
	}
	return ret, nil
}

func (f *RtaFilter) checkItem(ctx context.Context, item *model.FrameItem, rtaParam *RtaParam, info *rtadb.RTAInfo) bool {
	campID := item.GetBizItem().CampaignID
	if _, ok := rtaParam.notRtaCampaigns[campID]; ok {
		return true
	}

	if _, ok := rtaParam.notBidCampaigns[campID]; ok {
		return false
	}

	return f.checkRTA(ctx, item, rtaParam, info)
}

func (f *RtaFilter) checkRTA(ctx context.Context, item *model.FrameItem, rtaParam *RtaParam, info *rtadb.RTAInfo) bool {
	indexAd := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd
	advertiserID := item.GetBizItem().UserID
	if info == nil {
		return true
	}

	tokenResult := rtaParam.rtaResult[info.Token]
	if tokenResult == nil || tokenResult.Invalid() {
		return info.InvalidRequestAvailable == plutusModel.RTAInvalidRequestAllowDeliver
	}

	if indexAd.GetTargetType() == creativedb.TargetTypeDPA {
		if _, ok := tokenResult.BidStrategys[indexAd.GetStrategyID()]; !ok {
			return false
		}

		if rtaParam.strategySkus[indexAd.GetStrategyID()] == "" {
			return false
		}

		if sku := plutusModel.GetSkuObj(ctx, item); sku == nil {
			return false
		}

		if rtaParam.strategyBids[indexAd.GetStrategyID()] != 0 {
			plutusModel.SetRTABidCoefficient(ctx, item, rtaParam.strategyBids[indexAd.GetStrategyID()])
		}

		return true
	}

	if campaigns, ok := tokenResult.BidCampaigns[advertiserID]; ok {
		var bs *plutusContext.BidStrategy
		bs, ok = campaigns[plutusModel.GetCampaignID(ctx, item)]
		if bs != nil && bs.BidWeight <= plutusContext.MaxBidWeight {
			plutusModel.SetRTABidCoefficient(ctx, item, bs.BidWeight)
		}
		return ok
	}

	return false
}

func (f *RtaFilter) checkRTABidWeight(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	indexAd := plutusModel.GetIndexAd(ctx, item)

	if indexAd.GetTargetType() == creativedb.TargetTypeDPA {
		return true
	}

	if plutusModel.GetRTABidCoefficient(ctx, item) <= 0 {
		return true
	}

	var bidFloor float64
	var bidPrice float64

	switch plutusModel.GetBidType(ctx, item) {
	case plutusModel.BidTypeCPC:
		bidFloor = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
		bidPrice = plutusModel.GetBidPrice(ctx, item)
	case plutusModel.BidTypeOCPC:
		bidFloor = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			bidPrice = indexAd.GetConversionPrice()
		} else {
			bidPrice = plutusModel.GetBidPrice(ctx, item)
		}
	case plutusModel.BidTypeCPM:
		bidFloor = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor
		bidPrice = plutusModel.GetBidPrice(ctx, item)
	case plutusModel.BidTypeOCPM:
		bidFloor = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			bidPrice = indexAd.GetConversionPrice()
		} else {
			bidPrice = plutusModel.GetBidPrice(ctx, item)
		}
	default:
		return false
	}

	bidPrice *= plutusModel.GetRTABidCoefficient(ctx, item)
	return bidPrice >= bidFloor
}

func (f *RtaFilter) checkMB(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	if !plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.Valid {
		return true
	}

	if !slices.Contains(f.TokenKV.MobileRTA(), item.GetBizItem().UserID) {
		return true
	}

	result := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.Result
	if result == nil {
		return true
	}

	bs, ok := result.BidCampaigns[item.GetBizItem().UserID][item.GetBizItem().CampaignID]
	if !ok {
		return false
	}

	if f.MBThreshold <= 0 || bs == nil || bs.BidWeight <= 0 {
		return true
	}

	plutusItem.PlutusItem(item.GetBizItem().Pandora).MobileCoefficient = bs.BidWeight
	return bs.BidWeight > f.MBThreshold
}
