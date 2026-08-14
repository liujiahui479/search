package zplus

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	commonItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (r *RecallZPlus) buildGRPCResponse(reqContext *model.FrameRequestContext, response *promotion_deliver.GetPromotionContentResponse) []*model.FrameItem {
	if response == nil || len(response.GetContents()) == 0 {
		return nil
	}
	zoneID := reqContext.GetBizContext().ZoneID
	items := make([]*model.FrameItem, 0, len(response.GetContents()))
	for _, content := range response.GetContents() {
		if content.GetExtra() == "" {
			continue
		}
		item := adxItem.NewAdxItem(reqContext, adxItem.Ok, adxModel.BucketZPlus)
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		adxIt.Type = typeconv.ToPointer(adxItem.AdTypeContent)
		adxIt.BidPrice = typeconv.ToPointer(content.CompeteEcpm)
		adxIt.PartyID = adxItem.PartyIDZplus
		adxIt.BusinessUnit = assigner_engine_thrift.BusinessUnit_Content
		adxIt.PVID = typeconv.ToPointer(content.GetPvId())
		adxIt.ID = content.GetAdId()
		adxIt.Priority = adxorder.PriorityForBidding
		adsV2 := r.buildGRPCAdV2(zoneID, content)
		adxIt.NewAd = &assigner_engine_thrift.Ad2{
			AdsV2:        []*ad_v2.AdV2{adsV2},
			PvID:         reqContext.GetCommonContext().RequestId(),
			ContentType:  typeconv.ToPointer(content.ContentType.String()),
			ContentID:    typeconv.ToPointer(content.GetContentId()),
			Priority:     typeconv.ToPointer(adxorder.PriorityForBidding),
			Type:         typeconv.ToPointer(adxItem.AdTypeContent),
			Ecpm:         typeconv.ToPointer(content.GetCompeteEcpm()),
			BidPrice:     typeconv.ToPointer(content.GetBidPrice()),
			BusinessUnit: typeconv.ToPointer(assigner_engine_thrift.BusinessUnit_Content),
			ContentInfo: &ad_v2.ContentInfo{
				ContentIDZhi:   typeconv.ToPointer(content.GetContentId()),
				ContentTypeZhi: typeconv.ToPointer(content.GetContentType().String()),
			},

			FactBidPrice:   typeconv.ToPointer(content.GetBid()),
			DeliverXTracks: adsV2.DeliverXTracks,
		}
		adxIt.HTTPDeliverXTracks = adsV2.DeliverXTracks
		items = append(items, item)
	}
	return items
}

func (r *RecallZPlus) buildGRPCAdV2(zoneID int64, content *promotion_deliver.PromotionContent) *ad_v2.AdV2 {
	var extraInfo *commonItem.ZplusExtraInfo
	if err := json.Unmarshal([]byte(content.GetExtra()), &extraInfo); err != nil {
		log.Errorf(context.Background(), "zplus.buildAdV2 json.Unmarshal error:%s", err.Error())
		return &ad_v2.AdV2{}
	}
	adv2 := &ad_v2.AdV2{
		ID:               content.GetAdId(),
		AdZoneID:         zoneID,
		Creatives:        r.buildGRPCCreatives(content, extraInfo),
		ImpressionTracks: extraInfo.ImpressionTracks,
		ViewTracks:       extraInfo.ViewTracks,
		ClickTracks:      extraInfo.ClickTracks,
		CloseTracks:      extraInfo.CloseTracks,
		ConversionTracks: extraInfo.ConversionTracks,
		VideoTracks:      extraInfo.VideoTracks,
		DebugTracks:      extraInfo.DebugTracks,
		ViewXTracks:      extraInfo.ViewXTracks,
		DeliverXTracks:   extraInfo.DeliverXTracks,
		Expand:           r.buildExpand(extraInfo),
		EndpointTrack:    typeconv.ToPointer(content.GetEndpointTrack()),
		PartyID:          typeconv.ToPointer(adxItem.PartyIDZplus),
		IsContinuousItem: typeconv.ToPointer(content.GetIsContinuousItem()),
	}

	if adxModel.IsNext(zoneID) {
		adv2.ExperimentInfo = typeconv.ToPointer("{}")
	}
	return adv2
}

func (r *RecallZPlus) buildGRPCExpand(extraInfo *commonItem.ZplusExtraInfo) *ad_v2.Expand {
	if extraInfo == nil {
		return nil
	}
	return &ad_v2.Expand{
		Extra: map[string]string{
			"parameters": extraInfo.Parameters,
			"sign":       extraInfo.Sign,
		},
	}
}

func (r *RecallZPlus) buildGRPCAsset(extraInfo *commonItem.ZplusExtraInfo) *ad_v2.Asset {
	var zplusNewAsset *commonItem.ZplusNewAsset
	if extraInfo.NewAsset == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(extraInfo.NewAsset), &zplusNewAsset); err != nil {
		log.Errorf(context.Background(), "zplus.buildAsset json.Unmarshal error:%s", err.Error())
		return nil
	}

	return &ad_v2.Asset{
		BrandName:        zplusNewAsset.BrandName,
		BrandLogo:        zplusNewAsset.BrandLogo,
		Title:            zplusNewAsset.Title,
		Desc:             typeconv.ToPointer(zplusNewAsset.Desc),
		ImgSize:          typeconv.ToPointer(zplusNewAsset.ImgSize),
		LandingURL:       zplusNewAsset.LandingUrl,
		Cta:              typeconv.ToPointer(zplusNewAsset.Cta),
		ImgFullScreen:    typeconv.ToPointer(zplusNewAsset.ImgFullScreen),
		Imgs:             zplusNewAsset.Imgs,
		Icon:             typeconv.ToPointer(zplusNewAsset.Icon),
		AuthorFullName:   typeconv.ToPointer(zplusNewAsset.AuthorFullName),
		AuthorAvatarPath: typeconv.ToPointer(zplusNewAsset.AuthorAvatarPath),
		AdvertiserTag:    typeconv.ToPointer(zplusNewAsset.AdvertiserTag),
	}
}

func (r *RecallZPlus) buildGRPCCreatives(content *promotion_deliver.PromotionContent, extraInfo *commonItem.ZplusExtraInfo) []*ad_v2.Creative {
	ct := &ad_v2.Creative{
		ID:                typeconv.ToPointer(content.GetCreativeId()),
		Extra:             typeconv.ToPointer(content.GetExtra()),
		Token:             typeconv.ToPointer(content.GetContentToken()),
		CtID:              typeconv.ToPointer(content.GetCtId()),
		HistoryCtr:        typeconv.ToPointer(content.GetHistoryCtr()),
		DynamicTitleInfo:  r.buildGRPCDynamicTitle(content.DynamicTitle),
		IsVideoAnswer:     typeconv.ToPointer(content.GetIsVideoAnswer()),
		RelationScore:     typeconv.ToPointer(content.GetRelationScore()),
		IsPlantTree:       typeconv.ToPointer(content.GetIsPlantTree()),
		BizEncodedParams:  typeconv.ToPointer(content.GetBizEncodedParams()),
		RelationTaskScore: content.GetRelationTaskScore(),
		BidPrice:          typeconv.ToPointer(content.GetBidPrice()),
		ImageStyle:        typeconv.ToPointer(content.GetImageStyle()),
		ProtoInfo: &ad_v2.ProtoInfo{
			ContentToken: typeconv.ToPointer(content.GetContentToken()),
			ContentType:  content.GetContentType().String(),
		},
		FactCtr: typeconv.ToPointer(content.GetCtr()),
		FactCvr: typeconv.ToPointer(content.GetCvr()),
		Asset:   r.buildAsset(extraInfo),
	}
	switch content.GetRecallType() {

	}
	return []*ad_v2.Creative{ct}
}

func (r *RecallZPlus) buildGRPCDynamicTitle(dt *promotion_deliver.DynamicTitleInfo) *ad_v2.DynamicTitleInfo {
	if dt == nil {
		return nil
	}
	return &ad_v2.DynamicTitleInfo{
		TitleID:        typeconv.ToPointer(dt.GetDynamicTitleId()),
		Title:          typeconv.ToPointer(dt.GetDynamicTitle()),
		ContentID:      typeconv.ToPointer(dt.GetDtContentId()),
		ContentType:    typeconv.ToPointer(dt.GetDtContentType()),
		DynamicDesc:    typeconv.ToPointer(dt.GetDynamicDesc()),
		DynamicID:      typeconv.ToPointer(dt.GetDynamicId()),
		BertEmbedding:  dt.GetBertEmbedding(),
		SegmentResult_: dt.GetSegmentResult(),
	}
}
