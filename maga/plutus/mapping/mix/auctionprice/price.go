package auctionprice

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

func (a *AuctionPrices) computeEcpmPrice(_ context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) {
	var price float64
	zoneID := requestCtx.GetBizContext().ZoneID
	bidFloor := a.getBidFloor(requestCtx, item)
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ecpm := plutusItem.PlutusItem(item.GetBizItem().Pandora).EcpmScore

	switch {
	case ecpm == 0:
		price = bidFloor
	case item.GetBizItem().BidType == plutusModel.BidTypeOCPM:
		price = ecpm / plutusModel.AdCpmBaseUnit
	case item.GetBizItem().BidType == plutusModel.BidTypeCPC:
		price = item.GetBizItem().BidPrice
	case item.GetBizItem().BidType == plutusModel.BidTypeCPM:
		price = item.GetBizItem().BidPrice / plutusModel.AdCpmBaseUnit
	case pandoraItem.Ctr > 0:
		price = ecpm / pandoraItem.Ctr / plutusModel.AdCpmBaseUnit
	default:
		price = bidFloor
	}

	discount := 1.0
	if st := a.TokenKV.UserSupport(item.GetBizItem().UserID); st != nil && requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		if st.Cost > 0 {
			discount = st.Cost
			pandoraItem.RankFactor.SupportCost = st.Cost
			statsd.Increment(fmt.Sprintf("%s.rank.support_new.cost.type.user.id.%d.value.%d.count", zae.Service(), item.GetBizItem().UserID, int(st.Cost*text.N1K)))
		}

		if st.ECPM > 0 && (item.GetBizItem().BidType == plutusModel.BidTypeCPC || item.GetBizItem().BidType == plutusModel.BidTypeCPM) {
			discount *= st.ECPM
		}
	}

	price *= discount
	price = a.amendPrice(requestCtx, item, price)
	price = a.priceDiscount(requestCtx, item, zoneID, price)

	pandoraItem.Price = price
}

func (a *AuctionPrices) getBidFloor(requestCtx *model.FrameRequestContext, item *model.FrameItem) float64 {
	bidType := item.GetBizItem().BidType
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if bidType == plutusModel.BidTypeCPM || bidType == plutusModel.BidTypeOCPM {
		if item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 {
			return pandoraCtx.OCPMSecondBidFloor / plutusModel.AdCpmBaseUnit
		}
		return pandoraCtx.CpmBidFloor / plutusModel.AdCpmBaseUnit
	} else if bidType == plutusModel.BidTypeOCPC && item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 {

		return OcpcMinBidPrice
	}
	return pandoraCtx.CpcBidFloor
}

func (a *AuctionPrices) priceDiscount(requestCtx *model.FrameRequestContext, item *model.FrameItem, zoneID int64, price float64) float64 {
	if zone.IsZhiMengZone(zoneID) {
		zmRatio := a.zmChannelRatio(requestCtx.GetBizContext().Headers["zm-channel-ratio"])
		if zmRatio > 0 {
			price *= zmRatio
			plutusItem.PlutusItem(item.GetBizItem().Pandora).RankFactor.ZMDiscount = zmRatio
		}
		return price
	}
	return price
}

func (a *AuctionPrices) zmChannelRatio(headerRatio string) float64 {
	if headerRatio == "" {
		return 1
	}
	ratio, err := strconv.ParseFloat(headerRatio, 64)
	if err != nil {
		return 1
	}
	return ratio
}
