package auctionprice

import (
	"fmt"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	OcpcMinBidPrice = 0.1
)

func (a *AuctionPrices) amendPrice(requestCtx *model.FrameRequestContext, item *model.FrameItem, price float64) float64 {
	maxPrice, minPrice := a.getBidPrice(requestCtx, item)
	zoneID := requestCtx.GetBizContext().ZoneID
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	bizItem := item.GetBizItem()

	if a.isAderBoost(requestCtx, item) {
		minPrice = pandoraCtx.OCPCSecondBidFloor
	}
	if len(pandoraCtx.ContentCreativeID) > 0 && slices.Contains(pandoraCtx.ContentCreativeID, item.GetBizItem().CreativeID) {
		price = minPrice
	}

	if price > maxPrice && zoneID != modelZone.AdZoneZhiMengFeed {
		price = maxPrice
		statsd.Count(fmt.Sprintf("plutus-adserver-service.deliver.maxprice.aduserid.%d", bizItem.UserID), 1)
	}

	if price < minPrice {
		price = minPrice
	}

	return price
}

func (a *AuctionPrices) getBidPrice(requestCtx *model.FrameRequestContext, item *model.FrameItem) (maxPrice, minPrice float64) {
	bidType := item.GetBizItem().BidType
	if bidType == plutusModel.BidTypeOCPM || bidType == plutusModel.BidTypeCPM {
		if item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 {
			return a.getOCPMPrice(requestCtx, item)
		}
		return a.getCPMPrice(requestCtx, item)
	}
	if bidType == plutusModel.BidTypeOCPC && item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 {
		return a.getOCPCPrice(requestCtx, item)
	}
	return a.getCPCPrice(requestCtx, item)
}

func (a *AuctionPrices) getCPMPrice(requestCtx *model.FrameRequestContext, item *model.FrameItem) (maxPrice, minPrice float64) {
	maxPrice = item.GetBizItem().BidPrice / plutusModel.AdCpmBaseUnit
	minPrice = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor / plutusModel.AdCpmBaseUnit
	return
}

func (a *AuctionPrices) getOCPCPrice(requestCtx *model.FrameRequestContext, item *model.FrameItem) (maxPrice, minPrice float64) {
	estimateBid := plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateBid
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if estimateBid > 0 {
		maxPrice = estimateBid
	} else {

		maxPrice = pandoraCtx.CpcBidFloor
	}
	if slices.Contains(a.TokenKV.NotBidFloor(), item.GetBizItem().UserID) {
		minPrice = 0
	} else {
		minPrice = OcpcMinBidPrice
	}
	return
}

func (a *AuctionPrices) getOCPMPrice(requestCtx *model.FrameRequestContext, item *model.FrameItem) (maxPrice, minPrice float64) {
	estimateCpmBid := plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateCpmBid
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if estimateCpmBid > 0 {
		maxPrice = estimateCpmBid / plutusModel.AdCpmBaseUnit
		item.GetBizItem().BidPrice = estimateCpmBid
	} else {
		maxPrice = pandoraCtx.CpmBidFloor / plutusModel.AdCpmBaseUnit
	}
	minPrice = pandoraCtx.OCPMSecondBidFloor / plutusModel.AdCpmBaseUnit
	return
}

func (a *AuctionPrices) getCPCPrice(requestCtx *model.FrameRequestContext, item *model.FrameItem) (maxPrice, minPrice float64) {
	maxPrice = item.GetBizItem().BidPrice
	if slices.Contains(a.TokenKV.NotBidFloor(), item.GetBizItem().UserID) {
		minPrice = 0
	} else {
		minPrice = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
	}
	return
}

func (a *AuctionPrices) isAderBoost(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).IsNewAderBoost != 1 {
		return false
	}
	ss := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetUserSupportStage()
	if ss < 0 || ss > 2 {
		return false
	}

	return true
}
