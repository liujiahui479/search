package zplus

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	content_prod_thrift "git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"
	"git.in.zhihu.com/one-rpc-go/thrift-promotion-deliver-thrift/promotion_deliver_thrift"
	feature_content "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	commonItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/log"
)

func (r *RecallZPlus) constructResponse(ctx context.Context, reqContext *model.FrameRequestContext, response *promotion_deliver_thrift.PromotionResp) []*model.FrameItem {
	if response == nil || len(response.GetContents()) == 0 {
		return nil
	}
	zoneID := reqContext.GetBizContext().ZoneID
	items := make([]*model.FrameItem, 0, len(response.GetContents()))
	for _, content := range response.GetContents() {
		if !content.IsSetExtra() || content.GetExtra() == "" {
			continue
		}
		item := adxItem.NewAdxItem(reqContext, adxItem.Ok, adxModel.BucketZPlus)
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		adxIt.Type = typeconv.ToPointer(adxItem.AdTypeContent)
		adxIt.BidPrice = content.CompeteEcpm
		adxIt.PartyID = adxItem.PartyIDZplus
		adxIt.BusinessUnit = assigner_engine_thrift.BusinessUnit_Content
		adxIt.PVID = content.PvID
		adxIt.ID = content.GetAdID()
		adxIt.Priority = adxorder.PriorityForBidding
		adsV2 := r.buildAdV2(ctx, zoneID, content)
		adxIt.NewAd = &assigner_engine_thrift.Ad2{
			AdsV2:        []*ad_v2.AdV2{adsV2},
			PvID:         reqContext.GetCommonContext().RequestId(),
			ContentType:  typeconv.ToPointer(content.ContentType.String()),
			ContentID:    typeconv.ToPointer(content.GetContentID()),
			Priority:     typeconv.ToPointer(adxorder.PriorityForBidding),
			Type:         typeconv.ToPointer(adxItem.AdTypeContent),
			Ecpm:         content.CompeteEcpm,
			BidPrice:     content.BidPrice,
			BusinessUnit: typeconv.ToPointer(assigner_engine_thrift.BusinessUnit_Content),
			ContentInfo: &ad_v2.ContentInfo{
				ContentIDZhi:   typeconv.ToPointer(content.GetContentID()),
				ContentTypeZhi: typeconv.ToPointer(content.GetContentType().String()),
			},
			ParentSimScore: content.ParentSimScore,
			ItemSimScore:   content.ItemSimScore,
			FactBidPrice:   content.Bid,
		}
		adxIt.HTTPDeliverXTracks = adsV2.DeliverXTracks
		items = append(items, item)
	}
	return items
}

func (r *RecallZPlus) buildAdV2(ctx context.Context, zoneID int64, content *promotion_deliver_thrift.PromotionContent) *ad_v2.AdV2 {
	var extraInfo *commonItem.ZplusExtraInfo
	if err := json.Unmarshal([]byte(content.GetExtra()), &extraInfo); err != nil {
		log.Errorf(context.Background(), "zplus.buildAdV2 json.Unmarshal error:%s", err.Error())
		return &ad_v2.AdV2{}
	}
	adv2 := &ad_v2.AdV2{
		ID:               content.GetAdID(),
		AdZoneID:         zoneID,
		Creatives:        r.buildCreatives(ctx, content, extraInfo),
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
		EndpointTrack:    content.EndpointTrack,
		PartyID:          typeconv.ToPointer(adxItem.PartyIDZplus),
		IsContinuousItem: content.IsContinuousItem,
	}

	if adxModel.IsNext(zoneID) {
		adv2.ExperimentInfo = typeconv.ToPointer("{}")
	}
	return adv2
}

func (r *RecallZPlus) buildExpand(extraInfo *commonItem.ZplusExtraInfo) *ad_v2.Expand {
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

func (r *RecallZPlus) buildAsset(extraInfo *commonItem.ZplusExtraInfo) *ad_v2.Asset {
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

func (r *RecallZPlus) buildCreatives(ctx context.Context, content *promotion_deliver_thrift.PromotionContent, extraInfo *commonItem.ZplusExtraInfo) []*ad_v2.Creative {
	ct := &ad_v2.Creative{
		ID:                content.CreativeID,
		Extra:             content.Extra,
		Token:             content.ContentToken,
		CtID:              content.CtID,
		HistoryCtr:        content.HistoryCtr,
		DynamicTitleInfo:  r.buildDynamicTitle(content.DynamicTitle),
		IsVideoAnswer:     content.IsVideoAnswer,
		RelationScore:     content.RelationScore,
		IsPlantTree:       content.IsPlantTree,
		BizEncodedParams:  content.BizEncodedParams,
		RelationTaskScore: content.RelationTaskScore,
		BidPrice:          content.BidPrice,
		ImageStyle:        content.ImageStyle,
		ProtoInfo: &ad_v2.ProtoInfo{
			ContentToken: content.ContentToken,
			ContentType:  content.ContentType.String(),
		},
		Ctr:             content.Ctr,
		Cvr:             content.Cvr,
		DeepCvr:         content.DeepCvr,
		BidWeight:       content.BidWeight,
		FactCtr:         content.Ctr,
		FactCvr:         typeconv.ToPointer(float64(-1)),
		Asset:           r.buildAsset(extraInfo),
		MediaDetail:     r.buildImageBasicInfo(ctx, content.MediaDetail),
		FeedRankingInfo: content.GetFeedRankingInfo(),
	}
	if content.RecallType != nil {
		switch *content.RecallType {
		case promotion_deliver_thrift.SearchRecallType_HOT:
			ct.RecallType = ad_v2.SearchRecallTypePtr(ad_v2.SearchRecallType_HOT)
		case promotion_deliver_thrift.SearchRecallType_EMBEDDING:
			ct.RecallType = ad_v2.SearchRecallTypePtr(ad_v2.SearchRecallType_EMBEDDING)
		case promotion_deliver_thrift.SearchRecallType_TERM:
			ct.RecallType = ad_v2.SearchRecallTypePtr(ad_v2.SearchRecallType_TERM)
		case promotion_deliver_thrift.SearchRecallType_FESTIVAL:
			ct.RecallType = ad_v2.SearchRecallTypePtr(ad_v2.SearchRecallType_FESTIVAL)
		case promotion_deliver_thrift.SearchRecallType_NATURAL:
			ct.RecallType = ad_v2.SearchRecallTypePtr(ad_v2.SearchRecallType_NATURAL)
		}
	}
	return []*ad_v2.Creative{ct}
}

func (r *RecallZPlus) buildDynamicTitle(dt *promotion_deliver_thrift.DynamicTitleInfo) *ad_v2.DynamicTitleInfo {
	if dt == nil {
		return nil
	}
	return &ad_v2.DynamicTitleInfo{
		TitleID:        dt.DynamicTitleID,
		Title:          dt.DynamicTitle,
		ContentID:      dt.DtContentID,
		ContentType:    dt.DtContentType,
		DynamicDesc:    dt.DynamicDesc,
		DynamicID:      dt.DynamicID,
		BertEmbedding:  dt.BertEmbedding,
		SegmentResult_: dt.SegmentResult_,
	}
}

func (r *RecallZPlus) buildImageBasicInfo(ctx context.Context, mediaDetailByte []byte) []byte {
	if mediaDetailByte == nil {
		return nil
	}
	contentMediaDetail := &content_prod_thrift.ContentMediaDetail{}
	if err := json.Unmarshal(mediaDetailByte, contentMediaDetail); err != nil {
		log.Errorf(ctx, "content-prod.contentMediaDetail parse fail: %v", err)
		return nil
	}
	if contentMediaDetail == nil || len(contentMediaDetail.Images) == 0 {
		return nil
	}
	imageBasicInfos := make([]*feature_content.ImageBasicInfo, 0, len(contentMediaDetail.Images))
	for _, image := range contentMediaDetail.Images {
		if image == nil {
			continue
		}
		imageBasicInfos = append(imageBasicInfos, &feature_content.ImageBasicInfo{
			Token:           image.GetToken(),
			OriginToken:     image.GetOriginalToken(),
			GenerateToken:   "",
			Url:             image.GetURL(),
			Width:           image.GetWidth(),
			Height:          image.GetHeight(),
			ImgEmbedding:    nil,
			Level:           uint32(image.GetLevel()),
			HasQrCode:       image.GetHasQrCode(),
			IsUncomfortable: false,
			IsEmoji:         false,
			IsPlainText:     false,
			IsWatermark:     false,
		})
	}
	result, _ := json.Marshal(imageBasicInfos)
	return result
}
