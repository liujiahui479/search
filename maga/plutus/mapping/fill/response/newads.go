package response

import (
	"context"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	businessAd = 1
	innerAd    = 2
)

func (f *FillResponseLogic) constructNewAds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem, ads []*ad_v2.AdV2) []*assigner_engine_thrift.Ad2 {
	if len(ads) == 0 {
		return nil
	}

	if f.isRequiredMultiAds(requestCtx) {
		newAds := make([]*assigner_engine_thrift.Ad2, 0, len(ads))

		for i, ad := range ads {
			pvid := f.PVID(requestCtx, i)
			newAds = append(newAds, f.getAd2(ctx, requestCtx, user, ad, items[i], pvid))
		}
		return newAds
	}

	return []*assigner_engine_thrift.Ad2{f.getAd2(ctx, requestCtx, user, ads[0], items[0], requestCtx.GetBizContext().PVID)}
}

func (f *FillResponseLogic) isRequiredMultiAds(requestCtx *model.FrameRequestContext) bool {
	zoneID := requestCtx.GetBizContext().ZoneID

	if zoneID != modelZone.AdZoneAppFeed && zoneID != modelZone.AdZoneShortContainerAnswer && zoneID != modelZone.AdZoneShortContainerArticle && zoneID != modelZone.AdZoneZhiMengFeed && zoneID != modelZone.AdZoneFloatCorner && zoneID != modelZone.AdZoneAppRewardSelfWelfare {
		return false
	}

	if len(requestCtx.GetBizContext().AdSlotPositions) <= 1 {
		return false
	}
	return true
}

func (*FillResponseLogic) PVID(requestCtx *model.FrameRequestContext, n int) string {
	pvids := requestCtx.GetBizContext().PVIDs
	if len(pvids) <= n {
		return requestCtx.GetBizContext().PVID
	}
	return pvids[n]
}

func (f *FillResponseLogic) getAd2(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, ad *ad_v2.AdV2, item *model.FrameItem, pvID string) *assigner_engine_thrift.Ad2 {
	deliverXTracks := ad.DeliverXTracks
	deliverTracks := ad.DeliverTracks
	adsV2 := []*ad_v2.AdV2{ad}
	carouselItems := plutusItem.PlutusItem(item.GetBizItem().Pandora).CarouselItems
	if len(carouselItems) > 0 {
		carouselAdsV2s := f.constructAdsV2(ctx, requestCtx, user, carouselItems)
		deliverXTracks = f.ad2DeliverX(carouselAdsV2s, deliverXTracks)
		deliverTracks = f.ad2Deliver(carouselAdsV2s, deliverTracks)
		if len(carouselAdsV2s) == 0 {
			log.Error(ctx, "FillResponseLogic getAd2 len childrenAdsV2 error")
		}
		adsV2 = append(adsV2, carouselAdsV2s...)
	}
	indexAd := plutusModel.GetIndexAd(ctx, item)
	ecpm := f.getECPM(ctx, item)
	ad.BidPrice = f.constructAdBidPrice(requestCtx, ecpm)
	ad2 := &assigner_engine_thrift.Ad2{
		AdsV2:          adsV2,
		PvID:           pvID,
		Ecpm:           ecpm,
		Category:       f.constructCategory(indexAd.GetAgentID()),
		UID:            f.getContentUID(plutusModel.GetCreativeInfo(ctx, item).ContentUID),
		OcpxGoal:       typeconv.ToPointer(indexAd.GetOcpcGoal()),
		FactBidPrice:   typeconv.ToPointer(plutusModel.GetFactBidPrice(ctx, item)),
		DeliverXTracks: deliverXTracks,
		DeliverTracks:  deliverTracks,
	}
	ad.DeliverXTracks = nil
	return ad2
}

func (f *FillResponseLogic) constructAdBidPrice(requestCtx *model.FrameRequestContext, ecpm *int64) *int64 {
	if ecpm == nil || *ecpm == 0 {
		return nil
	}
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneAppAnswerNewBig, modelZone.AdZoneArticleBottom, modelZone.AdZoneAppQuestionFeed:
		return ecpm
	}

	if modelZone.IsPcSDKZone(requestCtx.GetBizContext().ZoneID) || modelZone.IsMSDKZone(requestCtx.GetBizContext().ZoneID) {
		return ecpm
	}

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch || requestCtx.GetBizContext().Prefetch {
		return nil
	}
	return ecpm
}

func (f *FillResponseLogic) ad2Deliver(ads []*ad_v2.AdV2, deliverTrack []string) []string {
	for _, ad := range ads {
		deliverTrack = append(deliverTrack, ad.DeliverTracks...)
		ad.DeliverTracks = nil
	}
	return deliverTrack
}

func (f *FillResponseLogic) ad2DeliverX(ads []*ad_v2.AdV2, deliverXTrack []string) []string {
	for _, ad := range ads {
		deliverXTrack = append(deliverXTrack, ad.DeliverXTracks...)
		ad.DeliverXTracks = nil
	}
	return deliverXTrack
}

func (f *FillResponseLogic) getECPM(
	ctx context.Context,
	item *model.FrameItem,
) *int64 {
	if ecpm := int64(plutusItem.PlutusItem(item.GetBizItem().Pandora).CarouselEcpmScore); ecpm > 0 {
		return typeconv.ToPointer(ecpm)
	}
	if ecpm := int64(plutusModel.GetEcpmScore(ctx, item)); ecpm > 0 {
		return typeconv.ToPointer(ecpm)
	}
	switch plutusModel.GetBidType(ctx, item) {
	case plutusModel.BidTypeCPC, plutusModel.BidTypeOCPC:
		if f.constructPerformancePreferred(ctx, item) != plutusModel.PerformancePreferredBottom {
			return typeconv.ToPointer(int64(plutusModel.GetPrice(ctx, item) * plutusModel.GetCtr(ctx, item) * plutusModel.AdCpmBaseUnit))
		}
	case plutusModel.BidTypeCPM, plutusModel.BidTypeOCPM:
		return typeconv.ToPointer(int64(plutusModel.GetPrice(ctx, item) * plutusModel.AdCpmBaseUnit))
	}
	return nil
}

func (f *FillResponseLogic) constructPerformancePreferred(
	ctx context.Context,
	item *model.FrameItem,
) int64 {
	if slices.Contains([]int64{plutusModel.RankSuggestionFirst, plutusModel.RankSuggestionCPC, plutusModel.RankSuggestionMixBid, plutusModel.RankSuggestionBottom}, plutusModel.GetSuggestion(ctx, item)) {
		return plutusModel.GetSuggestion(ctx, item)
	}
	return plutusModel.RankSuggestionCPC
}

func (f *FillResponseLogic) constructCategory(agentID int64) *int64 {
	caid := typeconv.ToPointer(int64(businessAd))
	if IsInternalAgent(agentID) {
		caid = typeconv.ToPointer(int64(innerAd))
	}
	return caid
}

func (f *FillResponseLogic) getContentUID(contentUID int64) *int64 {
	if contentUID > 0 {
		return typeconv.ToPointer(contentUID)
	}
	return nil
}
