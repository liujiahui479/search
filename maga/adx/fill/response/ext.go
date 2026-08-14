package response

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (f *Fill) getSearchSpeedCards(cards []*assigner_engine_thrift.SearchCard) []*assigner_thrift.SearchCard {
	result := make([]*assigner_thrift.SearchCard, 0, len(cards))
	if cards == nil {
		return result
	}
	for _, card := range cards {
		c := &assigner_thrift.SearchCard{
			ContentID:   card.ContentID,
			ContentType: card.ContentType,
		}
		result = append(result, c)
	}
	return result
}

func (f *Fill) getAttachedJSONStr(ctx context.Context, attached *assigner_engine_thrift.AttachedInfo) *string {
	var result *string
	if attached != nil {
		attachJSON, err := json.Marshal(attached)
		if err != nil {
			log.Errorf(ctx, "NewAds Attached json.Marshal error: %s", err)
			return nil
		}
		attachStr := string(attachJSON)
		result = &attachStr
	}
	return result
}

func (f *Fill) buildExt(ctx context.Context, ad *assigner_engine_thrift.Ad2, req *model.FrameRequestContext) *assigner_thrift.Ext {
	zoneID := req.GetBizContext().ZoneID
	adxCtx := adxContext.AdxContext(req.GetBizContext().Pandora)
	var ci *assigner_thrift.ContentInfo
	if ad.ContentInfo != nil {
		ci = &assigner_thrift.ContentInfo{
			ContentIDZhi:        ad.ContentInfo.ContentIDZhi,
			ContentTypeZhi:      ad.ContentInfo.ContentTypeZhi,
			ZfeatureContentInfo: ad.ContentInfo.ZfeatureContentInfo,
			AuthorID:            ad.ContentInfo.AuthorID,
			ParentID:            ad.ContentInfo.ParentID,
			Title:               ad.ContentInfo.Title,
			ContentEmbedding:    ad.ContentInfo.ContentEmbedding,
		}
	}
	var creativeID int64
	var newExtra string
	partyID := assigner_thrift.PartyID_UNKOWN //nolint:misspell
	endpointTrack := ""
	var factCtr, factCvr, deepCvr = typeconv.ToPointer(float64(-1)), typeconv.ToPointer(float64(-1)), typeconv.ToPointer(float64(-1))
	var presetWord *string
	var isContinueItem bool
	var relationScore *float64
	if len(ad.GetAdsV2()) > 0 {
		partyID = assigner_thrift.PartyID(ad.GetAdsV2()[0].GetPartyID())
		endpointTrack = ad.GetAdsV2()[0].GetEndpointTrack()
		isContinueItem = ad.GetAdsV2()[0].GetIsContinuousItem()
		if len(ad.GetAdsV2()[0].GetCreatives()) > 0 {
			creativeID = ad.GetAdsV2()[0].GetCreatives()[0].GetID()
			newExtra = ad.GetAdsV2()[0].GetCreatives()[0].GetExtra()
			if ad.GetAdsV2()[0].GetCreatives()[0].IsSetFactCtr() {
				factCtr = ad.GetAdsV2()[0].GetCreatives()[0].FactCtr
			}
			if ad.GetAdsV2()[0].GetCreatives()[0].IsSetFactCvr() {
				factCvr = ad.GetAdsV2()[0].GetCreatives()[0].FactCvr
			}
			if ad.GetAdsV2()[0].GetCreatives()[0].IsSetPresetWord() {
				presetWord = ad.GetAdsV2()[0].GetCreatives()[0].PresetWord
			}
			if ad.GetAdsV2()[0].GetCreatives()[0].IsSetRelationScore() {
				relationScore = ad.GetAdsV2()[0].GetCreatives()[0].RelationScore
			}
			if ad.GetAdsV2()[0].GetCreatives()[0].IsSetDeepCvr() {
				deepCvr = ad.GetAdsV2()[0].GetCreatives()[0].DeepCvr
			}
		}
	}
	var deliverXTracks []string
	if adxCtx.IsBiddingZone {
		deliverXTracks = ad.DeliverXTracks
	}
	ecpm := ad.GetEcpm()
	commercialEcpm := float64(ecpm) / 1000.0
	return &assigner_thrift.Ext{
		ContentID:        ad.ContentID,
		ContentType:      ad.ContentType,
		Priority:         ad.Priority,
		Ecpm:             &ecpm,
		Type:             ad.Type,
		UID:              ad.UID,
		QuestionID:       ad.QuestionID,
		ContentInfo:      ci,
		Cards:            f.getSearchSpeedCards(ad.GetCards()),
		Attached:         f.getAttachedJSONStr(ctx, ad.GetAttached()),
		AdPositions:      ad.AdPositions,
		PositionIndex:    ad.PositionIndex,
		PartyID:          assigner_thrift.PartyIDPtr(partyID),
		CreativeID:       typeconv.ToPointer(creativeID),
		EndpointTrack:    typeconv.ToPointer(endpointTrack),
		NewExtra_:        typeconv.ToPointer(newExtra),
		CommercialEcpm:   typeconv.ToPointer(commercialEcpm),
		IsPreview:        typeconv.ToPointer(adxCtx.IsPreview),
		IsContinuousItem: typeconv.ToPointer(isContinueItem),
		AuctionType:      getAuctionType(ad, zoneID),
		FactCtr:          factCtr,
		FactCvr:          factCvr,
		FactBidPrice:     ad.FactBidPrice,
		PresetWord:       presetWord,
		DeliverTracks:    deliverXTracks,
		ParentSimScore:   ad.ParentSimScore,
		ItemSimScore:     ad.ItemSimScore,
		RelationScore:    relationScore,
		DeepCvr:          deepCvr,
	}
}

func getAuctionType(ad *assigner_engine_thrift.Ad2, zoneID int64) *int64 {
	if adzone.AdZoneID(zoneID) != adzone.AdZoneID_ADZONE_APP_FEED && adzone.AdZoneID(zoneID) != adzone.AdZoneID_ADZONE_WEB_FEED {
		return nil
	}
	if ad.GetPriority() <= adxorder.PriorityForBidding {
		return typeconv.ToPointer(int64(1))
	}
	return typeconv.ToPointer(int64(0))
}
