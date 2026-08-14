package plutus

import (
	"context"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	defaultTimeout       = 250
	feedTimeout          = 500
	articleBottomTimeout = 420
	nextTimeout          = 350
	searchTimeout        = 290
)

func (r *RecallPlutus) response(ctx context.Context, requestContext *model.FrameRequestContext, response *assigner_engine_thrift.Response) (items, bottomItems []*model.FrameItem) {
	if response == nil {
		return nil, nil
	}
	resp, bottomResp := r.splitResponse(response)
	bottom := r.constructResponse(ctx, requestContext, bottomResp, true)
	return r.constructResponse(ctx, requestContext, resp, false), bottom
}

func (r *RecallPlutus) splitResponse(response *assigner_engine_thrift.Response) (resp, bottomResp *assigner_engine_thrift.Response) {
	newAdsSize := len(response.NewAds_)
	resp = assigner_engine_thrift.NewResponse()
	bottomResp = assigner_engine_thrift.NewResponse()
	for adIndex, ad := range response.Ads {
		res := resp
		if ad != nil && ad.GetElevatePriority() == adxItem.LowerPriority {
			res = bottomResp
		}
		if adIndex < newAdsSize {
			res.NewAds_ = append(res.NewAds_, response.NewAds_[adIndex])
		}
		res.Ads = append(res.Ads, ad)
	}
	resp.Msg, bottomResp.Msg = response.Msg, response.Msg
	resp.Code, bottomResp.Code = response.Code, response.Code
	resp.AdPosition, bottomResp.AdPosition = response.AdPosition, response.AdPosition
	resp.Thirds = response.Thirds
	return resp, bottomResp
}

func (r *RecallPlutus) constructResponse(ctx context.Context, requestContext *model.FrameRequestContext, response *assigner_engine_thrift.Response, isBottom bool) []*model.FrameItem {
	if response == nil {
		return nil
	}

	if len(response.Ads) > len(response.NewAds_) && len(response.NewAds_) > 0 {
		response.Ads = response.Ads[:len(response.NewAds_)]
	}
	if len(response.Ads) != len(response.NewAds_) {
		return nil
	}
	items := make([]*model.FrameItem, 0, len(response.NewAds_))
	for adIndex, ad := range response.Ads {
		if ad == nil {
			log.Errorf(ctx, "response get a nil ad at[%d]", adIndex)
			continue
		}
		item := adxItem.NewAdxItem(requestContext, adxItem.Ok, adxModel.BucketPlutus)
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		adxIt.Type = typeconv.ToPointer(adxItem.AdTypeAd)
		adxIt.ID = ad.GetID()
		adxIt.Name = ad.GetName()
		adxIt.IsBottom = isBottom
		adxIt.AdPosition = response.AdPosition
		adxIt.Category = ad.GetCategory()
		adxIt.AdVerb = ad.GetAdVerb()
		adxIt.Template = ad.GetTemplate()
		adxIt.AgentID = ad.GetAgentID()
		adxIt.ImpressionTracks = ad.GetImpressionTracks()
		adxIt.ClickTracks = ad.GetClickTracks()
		adxIt.ExternalClickURL = ad.ExternalClickURL
		adxIt.ConversionTracks = ad.GetConversionTracks()
		adxIt.ViewTracks = ad.GetViewTracks()
		adxIt.CloseTracks = ad.GetCloseTracks()
		adxIt.RevertCloseTrack = ad.RevertCloseTrack
		adxIt.VideoTracks = ad.VideoTracks
		adxIt.DebugTracks = ad.DebugTracks
		adxIt.EffectTracks = ad.EffectTracks
		adxIt.ZaAdInfo = ad.GetZaAdInfo()
		adxIt.ZaAdInfoJSON = ad.ZaAdInfoJSON
		adxIt.DisplayAdvertisingTag = typeconv.ToPointer(ad.DisplayAdvertisingTag)
		adxIt.LandPrefetch = ad.GetLandPrefetch()
		adxIt.Style = ad.Style
		adxIt.ExperimentInfo = ad.ExperimentInfo
		adxIt.DownloadSilent = ad.DownloadSilent
		adxIt.ConversionTrackJs = ad.ConversionTrackJs
		adxIt.IsSpeeding = ad.IsSpeeding
		adxIt.CdnMap = ad.CdnMap
		adxIt.DeliverID = ad.DeliverID
		adxIt.PartyID = adxItem.PartyIDPlutus
		adxIt.Creatives = r.constructCreative(ctx, ad.Creatives)
		adxIt.Priority = r.getPriority(ad.GetElevatePriority(), isBottom, requestContext.GetBizContext().ZoneID)
		adxIt.BusinessUnit = assigner_engine_thrift.BusinessUnit_Effect
		adxIt.NewAd = r.constructNewAds(response.NewAds_[adIndex])
		adxIt.NewAd.Priority = typeconv.ToPointer(adxIt.Priority)
		adxIt.NewAd.Type = adxIt.Type
		adxIt.NewAd.BusinessUnit = typeconv.ToPointer(adxIt.BusinessUnit)
		adxIt.PVID = typeconv.ToPointer(adxIt.NewAd.PvID)
		adxIt.BidPrice = adxIt.NewAd.Ecpm
		adxIt.TrafficSource = adxIt.NewAd.AdsV2[0].TrafficSource
		adxIt.HTTPDeliverXTracks = adxIt.NewAd.GetDeliverXTracks()
		adxIt.HTTPDeliverTracks = adxIt.NewAd.GetDeliverTracks()
		items = append(items, item)
	}
	return items
}

func (r *RecallPlutus) constructNewAds(ad2 *assigner_engine_thrift.Ad2) *assigner_engine_thrift.Ad2 {
	for _, adv2 := range ad2.AdsV2 {
		adv2.PartyID = typeconv.ToPointer(adxItem.PartyIDPlutus)
	}
	return ad2
}

func (r *RecallPlutus) constructCreative(ctx context.Context, creatives []*assigner_engine_thrift.Creative) []*adxItem.Creative {
	results := make([]*adxItem.Creative, 0, len(creatives))
	for creativeIndex, creative := range creatives {
		if creative == nil {
			log.Errorf(ctx, "plutus response get a nil creative at ad[%d]creative[%d]", creativeIndex, creativeIndex)
			continue
		}
		ct := &adxItem.Creative{
			LandingURL:      creative.GetLandingURL(),
			Image:           creative.Image,
			Image2x:         creative.Image_2x,
			VideoID:         creative.VideoID,
			Title:           creative.Title,
			Description:     creative.Description,
			DeepURL:         creative.DeepURL,
			Button:          creative.Button,
			ActionButton:    creative.ActionButton,
			AppPromotionURL: creative.AppPromotionURL,
			ImageBottom:     creative.ImageBottom,
			NativeURL:       creative.NativeURL,
			Canvas:          creative.GetCanvas(),
			PackageName:     creative.PackageName,
			VideoWatchNum:   creative.VideoWatchNum,
			Icon:            creative.Icon,
			CreativeID:      creative.CreativeID,
			Footer:          r.constructFooter(creative),
			Cta:             r.constructCta(creative),
			Brand:           r.constructBrand(creative),
			Prefetch:        r.constructPrefetch(creative),
			Resource:        r.constructResource(creative),
			ProtoInfo:       r.constructProtoInfo(creative),
			ImageRatioExt:   r.constructImageRatioExtra(creative),
			AppInfo:         r.constructAppInfo(creative),
			ShowNum:         r.constructShowNum(creative),
			Window:          r.constructWindow(creative),
			VideoSpec:       r.constructVideoInfo(creative),
			Gallery:         r.constructGallery(creative),
		}
		results = append(results, ct)
	}
	return results
}

func (r *RecallPlutus) getTimeout(zoneID int64) time.Duration {
	timeout := defaultTimeout
	switch adzone.AdZoneID(zoneID) {
	case adzone.AdZoneID_ADZONE_APP_FEED, adzone.AdZoneID_ADZONE_APP_QUESTION_FEED:
		timeout = feedTimeout
	case adzone.AdZoneID_ADZONE_APP_ANSWER_NEW_BIG, adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ANSWER, adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ARTICLE:
		timeout = nextTimeout
	case adzone.AdZoneID_ADZONE_APP_SEARCH_PAGE:
		timeout = searchTimeout
	case adzone.AdZoneID_ADZONE_APP_ARTICLE_BOTTOM:
		timeout = articleBottomTimeout
	case adzone.AdZoneID_ADZONE_APP_HOT_SEARCH_8:
		timeout = 200
	case adzone.AdZoneID_ADZONE_APP_WELFARE_SELF_TREWARD:
		timeout = 550
	}
	return time.Duration(timeout) * time.Millisecond
}

func (r *RecallPlutus) getPriority(elevatePriority int64, isBottom bool, zoneID int64) int64 {
	if elevatePriority == 1 {
		return adxorder.PriorityPlutusElevate
	}
	if isBottom {
		return adxorder.PriorityPlutusBottom
	}
	return adxorder.PriorityForBidding
}

func (r *RecallPlutus) constructFooter(creative *assigner_engine_thrift.Creative) *assigner_thrift.Element {
	if creative.GetFooter() == nil {
		return nil
	}
	footer := &assigner_thrift.Element{
		Value: creative.GetFooter().GetValue(),
	}
	if creative.GetFooter().GetClickInfo() != nil {
		footer.ClickInfo = &assigner_thrift.ClickInfo{
			Type:  creative.GetFooter().GetClickInfo().GetType(),
			ID:    creative.GetFooter().GetClickInfo().ID,
			Land:  creative.GetFooter().GetClickInfo().Land,
			Links: creative.GetFooter().GetClickInfo().GetLinks(),
		}
	}
	return footer
}

func (r *RecallPlutus) constructCta(creative *assigner_engine_thrift.Creative) *assigner_thrift.Element {
	if creative.GetCta() == nil {
		return nil
	}
	cta := &assigner_thrift.Element{
		Value: creative.GetCta().GetValue(),
	}
	if creative.GetCta().GetClickInfo() != nil {
		cta.ClickInfo = &assigner_thrift.ClickInfo{
			Type:  creative.GetCta().GetClickInfo().GetType(),
			ID:    creative.GetCta().GetClickInfo().ID,
			Land:  creative.GetCta().GetClickInfo().Land,
			Links: creative.GetCta().GetClickInfo().GetLinks(),
		}
	}
	return cta
}

func (r *RecallPlutus) constructBrand(creative *assigner_engine_thrift.Creative) *adxItem.Brand {
	if creative.GetBrand() == nil {
		return nil
	}
	brand := &adxItem.Brand{
		ID:   creative.GetBrand().GetID(),
		Name: creative.GetBrand().GetName(),
		Logo: creative.GetBrand().GetLogo(),
	}
	if creative.GetBrand().GetClickInfo() != nil {
		brand.ClickInfo = &assigner_thrift.ClickInfo{
			Type:  creative.GetBrand().GetClickInfo().GetType(),
			ID:    creative.GetBrand().GetClickInfo().ID,
			Land:  creative.GetBrand().GetClickInfo().Land,
			Links: creative.GetBrand().GetClickInfo().GetLinks(),
		}
	}
	return brand
}

func (r *RecallPlutus) constructPrefetch(creative *assigner_engine_thrift.Creative) *assigner_thrift.Prefetch {
	if creative.GetPrefetch() == nil {
		return nil
	}
	return &assigner_thrift.Prefetch{
		StartTime:          creative.GetPrefetch().GetStartTime(),
		EndTime:            creative.GetPrefetch().GetEndTime(),
		MaxImpressionTimes: creative.GetPrefetch().GetMaxImpressionTimes(),
		ViewInterval:       creative.GetPrefetch().GetViewInterval(),
	}
}

func (r *RecallPlutus) constructResource(creative *assigner_engine_thrift.Creative) *assigner_thrift.Resource {
	if creative.GetResource() == nil {
		return nil
	}
	return &assigner_thrift.Resource{
		PullRefreshLoadingImage: creative.GetResource().PullRefreshLoadingImage,
		PullRefreshFallImage:    creative.GetResource().GetPullRefreshFallImage(),
		PullRefreshFloatImage:   creative.GetResource().PullRefreshFloatImage,
		PullRefreshText:         creative.GetResource().PullRefreshText,
		PullRefreshHarderText:   creative.GetResource().PullRefreshHarderText,
	}
}

func (r *RecallPlutus) constructProtoInfo(creative *assigner_engine_thrift.Creative) *assigner_thrift.ProtoInfo {
	if creative.ContentType == nil {
		return nil
	}
	return &assigner_thrift.ProtoInfo{
		ContentType: creative.GetContentType(),
		TargetID:    creative.TargetID,
		TargetToken: creative.TargetToken,
	}
}

func (r *RecallPlutus) constructImageRatioExtra(creative *assigner_engine_thrift.Creative) *assigner_thrift.ImageRatio {
	if creative.GetImageRatioExtra() == nil {
		return nil
	}
	return &assigner_thrift.ImageRatio{
		Width:  creative.ImageRatioExtra.GetWidth(),
		Height: creative.ImageRatioExtra.GetHeight(),
	}
}

func (r *RecallPlutus) constructAppInfo(creative *assigner_engine_thrift.Creative) *assigner_thrift.AppInfo {
	if creative.GetAppInfo() == nil {
		return nil
	}
	return &assigner_thrift.AppInfo{
		Desc:     creative.GetAppInfo().Desc,
		DownNum:  creative.GetAppInfo().DownNum,
		Score:    creative.GetAppInfo().Score,
		VoterNum: creative.GetAppInfo().VoterNum,
	}
}

func (r *RecallPlutus) constructWindow(creative *assigner_engine_thrift.Creative) *assigner_thrift.Window {
	if creative.GetWindow() == nil {
		return nil
	}
	return &assigner_thrift.Window{
		URL:             creative.GetWindow().URL,
		Name:            creative.GetWindow().Name,
		SellPri:         creative.GetWindow().SellPri,
		OriPri:          creative.GetWindow().OriPri,
		SellerName:      creative.GetWindow().SellerName,
		SellerSite:      creative.GetWindow().SellerSite,
		SellerSiteTrack: creative.GetWindow().SellerSiteTrack,
		SellerDeeplink:  creative.GetWindow().SellerDeeplink,
	}
}

func (r *RecallPlutus) constructShowNum(creative *assigner_engine_thrift.Creative) *assigner_thrift.ShowNum {
	if creative.GetShowNum() == nil {
		return nil
	}
	return &assigner_thrift.ShowNum{
		ViewNum:    creative.GetShowNum().ViewNum,
		FollowNum:  creative.GetShowNum().FollowNum,
		VoteupNum:  creative.GetShowNum().VoteupNum,
		CommentNum: creative.GetShowNum().CommentNum,
		AnswerNum:  creative.GetShowNum().AnswerNum,
	}
}

func (r *RecallPlutus) constructVideoInfo(creative *assigner_engine_thrift.Creative) *ad_v2.VideoSpec {
	if creative.GetVideoInfo() == nil {
		return nil
	}
	return &ad_v2.VideoSpec{
		PlayDuration: creative.GetVideoInfo().PlayDuration,
		FullScreen:   creative.GetVideoInfo().Fullscreen,
	}
}

func (r *RecallPlutus) constructGallery(creative *assigner_engine_thrift.Creative) []*assigner_thrift.ImageAsset {
	if len(creative.Gallery) == 0 {
		return nil
	}
	imageAssets := make([]*assigner_thrift.ImageAsset, 0, len(creative.Gallery))
	for _, g := range creative.Gallery {
		imageAssets = append(imageAssets, &assigner_thrift.ImageAsset{URL: g.URL, Description: g.Description})
	}
	return imageAssets
}
