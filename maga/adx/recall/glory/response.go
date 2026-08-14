package glory

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (r *RecallGlory) Response(ctx context.Context, reqContext *model.FrameRequestContext, response *assigner_engine_thrift.Response) (items []*model.FrameItem, pdbThirds []*adxItem.PDBThird) {
	resp, _ := r.splitResponse(response)
	return r.buildAD(ctx, reqContext, resp, false), r.constructPDBThirds(response)
}

func (r *RecallGlory) splitResponse(response *assigner_engine_thrift.Response) (resp, bottomResp *assigner_engine_thrift.Response) {
	if response == nil {
		return nil, nil
	}
	newAdsSize := len(response.NewAds_)
	deliverCbSize := 0
	if response.DeliverCb != nil {
		deliverCbSize = len(response.DeliverCb.RedisCmds)
	}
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
		if adIndex < deliverCbSize {
			if res.DeliverCb == nil {
				res.DeliverCb = &assigner_engine_thrift.DeliverCallback{}
			}
			res.DeliverCb.RedisCmds = append(res.DeliverCb.RedisCmds, response.DeliverCb.RedisCmds[adIndex])
		}
		res.Ads = append(res.Ads, ad)
	}
	resp.Msg, bottomResp.Msg = response.Msg, response.Msg
	resp.Code, bottomResp.Code = response.Code, response.Code
	resp.AdPosition, bottomResp.AdPosition = response.AdPosition, response.AdPosition
	resp.Thirds = response.Thirds
	return resp, bottomResp
}

func (r *RecallGlory) buildAD(ctx context.Context, reqContext *model.FrameRequestContext, response *assigner_engine_thrift.Response, isBottom bool) []*model.FrameItem {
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
		adWrapper := response.NewAds_[adIndex]
		if ad == nil {
			log.Errorf(ctx, "glory response get a nil ad at[%d]", adIndex)
			continue
		}
		item := adxItem.NewAdxItem(reqContext, adxItem.Ok, adxModel.BucketGlory)
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		adxIt.AdPosition = response.AdPosition
		adxIt.IsBottom = isBottom
		adxIt.HTTPDeliverTracks = adWrapper.DeliverTracks
		adxIt.Type = adWrapper.Type
		adxIt.ID = ad.GetID()
		adxIt.Name = ad.GetName()
		adxIt.BusinessUnit = assigner_engine_thrift.BusinessUnit_Brand
		adxIt.Category = ad.GetCategory()
		adxIt.AdVerb = ad.GetAdVerb()
		adxIt.Template = ad.GetTemplate()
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
		adxIt.DeliverID = ad.DeliverID
		adxIt.ExperimentInfo = ad.ExperimentInfo
		adxIt.DownloadSilent = ad.DownloadSilent
		adxIt.ConversionTrackJs = ad.ConversionTrackJs
		adxIt.IsSpeeding = ad.IsSpeeding
		adxIt.CdnMap = ad.CdnMap
		adxIt.IsNewWebview = &ad.IsNewWebview
		adxIt.PartyID = adxItem.PartyIDGlory
		adxIt.Creatives = r.constructCreative(ctx, ad.Creatives)
		adxIt.Priority = r.getPriority(isBottom)
		adxIt.NewAd = r.constructNewAds(response.NewAds_[adIndex])
		adxIt.NewAd.Priority = typeconv.ToPointer(adxIt.Priority)
		adxIt.NewAd.BusinessUnit = typeconv.ToPointer(adxIt.BusinessUnit)
		adxIt.PVID = typeconv.ToPointer(adxIt.NewAd.GetPvID())
		if len(response.NewAds_[adIndex].AdsV2) > adIndex && response.NewAds_[adIndex].AdsV2[adIndex].GetOpenDark() {
			adxIt.IsDarkAsset = true
		}
		items = append(items, item)
	}
	return items
}

func (r *RecallGlory) constructNewAds(ad2 *assigner_engine_thrift.Ad2) *assigner_engine_thrift.Ad2 {
	for _, adv2 := range ad2.AdsV2 {
		adv2.PartyID = typeconv.ToPointer(adxItem.PartyIDGlory)
	}
	return ad2
}

func (r *RecallGlory) constructCreative(ctx context.Context, creatives []*assigner_engine_thrift.Creative) []*adxItem.Creative {
	results := make([]*adxItem.Creative, 0, len(creatives))
	for creativeIndex, creative := range creatives {
		if creative == nil {
			log.Errorf(ctx, "response get a nil creative at ad[%d]creative[%d]", creativeIndex, creativeIndex)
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
			VideoWatchNum:   creative.VideoWatchNum,
			CreativeID:      creative.CreativeID,
			Icon:            creative.Icon,
			PackageName:     creative.PackageName,
			ImageBottom:     creative.ImageBottom,
			AppPromotionURL: creative.AppPromotionURL,
			NativeURL:       creative.NativeURL,
			Canvas:          creative.Canvas,
			Footer:          r.constructFooter(creative),
			Cta:             r.constructCta(creative),
			Brand:           r.constructBrand(creative),
			Prefetch:        r.constructPrefetch(creative),
			Resource:        r.constructResource(creative),
			ProtoInfo:       r.constructProtoInfo(creative),
			Recommend:       r.constructRecommend(creative),
			Sponsor:         r.constructSponsor(creative),
			Activity:        r.constructActivity(creative),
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

func (r *RecallGlory) constructPDBThirds(response *assigner_engine_thrift.Response) []*adxItem.PDBThird {
	if response == nil || len(response.GetThirds()) == 0 {
		return nil
	}
	pdbThirds := make([]*adxItem.PDBThird, 0, len(response.GetThirds()))
	for _, third := range response.GetThirds() {
		pdbThirds = append(pdbThirds, &adxItem.PDBThird{
			PlatformID:             third.GetPlatformID(),
			AdID:                   third.GetAdID(),
			CampaignID:             third.GetCampaignID(),
			Category:               third.GetCategory(),
			AdUserID:               third.GetAdUserID(),
			DealID:                 third.DealID,
			ZhDealID:               third.GetZhihuDealID(),
			TemplateName:           third.TemplateName,
			Style:                  third.Style,
			NewStyle:               third.NewStyle_,
			StartTime:              third.GetStartTime(),
			EndTime:                third.GetEndTime(),
			IntelSplice:            third.IntelSplice,
			MaskSwitch:             third.MaskSwitch,
			LaunchHotZoneText:      third.LaunchHotZoneText,
			LaunchHotZoneAnimation: third.LaunchHotZoneAnimation,
			Shake:                  third.Shake,
			ClickButtonStyles:      third.GetClickButtonStyles(),
			LaunchHotZoneStyle:     third.LaunchHotZoneStyle,
			SwipeDistance:          third.GetSwipeDistance(),
			SwipeAnimation:         third.GetSwipeAnimation(),
			Buttons:                third.GetButtons(),
			UISkipButton:           third.UISkipButton,
			UIClickButton:          third.UIClickButton,
			UIAdTag:                third.UIAdTag,
			DropMaterial:           third.DropMaterial,
			DynamicEffect:          third.GetDynamicEffect(),
			AnimateStyleConfig:     third.AnimateStyleConfig,
			RealtimeLanding:        third.RealtimeLanding,
			Weight:                 third.GetWeight(),
			CloseLogo:              third.CloseLogo,
			CostType:               third.GetCostType(),
			BrandID:                third.GetBrandID(),
			DoubleJump:             third.DoubleJump,
			InterceptCall:          third.InterceptCall,
			QuickBackJump:          third.QuickBackJump,
			GroundControl:          third.GroundControl,
			FlowStrategy:           third.FlowStrategy,
			DarkZone:               third.GetDarkZoneID(),
		})
	}
	return pdbThirds
}

func (r *RecallGlory) getPriority(isBottom bool) int64 {
	if isBottom {
		return adxorder.PriorityGloryBottom
	}
	return adxorder.PriorityGlory
}
