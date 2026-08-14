package response

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	uuid "github.com/satori/go.uuid"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

func (f *FillResponseLogic) constructAdsV2(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*ad_v2.AdV2 {

	if !f.canAdsV2(ctx, requestCtx, items) {
		return nil
	}

	adsV2 := make([]*ad_v2.AdV2, 0, len(items))
	for index, item := range items {
		adV2 := f.constructAdV2(ctx, requestCtx, user, item, index)
		if f.shouldDropLaunchBallStyleAdV2(requestCtx, adV2) {
			continue
		}
		adsV2 = append(adsV2, adV2)
	}

	return adsV2
}

const disableInteractiveStyleVersion = "10.94.0"

func (f *FillResponseLogic) shouldDropLaunchBallStyleAdV2(requestCtx *model.FrameRequestContext, adV2 *ad_v2.AdV2) bool {
	if requestCtx == nil || adV2 == nil || requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch {
		return false
	}
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, disableInteractiveStyleVersion) {
		return false
	}
	if len(adV2.Creatives) == 0 || adV2.Creatives[0] == nil || adV2.Creatives[0].Asset == nil {
		return false
	}
	return adV2.Creatives[0].Asset.GetSwipeAnimation() == "ball_multiway"
}

func (f *FillResponseLogic) canAdsV2(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) bool {
	if len(items) == 0 {
		return false
	}

	for _, item := range items {
		if !f.constructAdJSON(ctx, requestCtx, item, f.constructNewStyle(ctx, requestCtx, item)) {
			return false
		}
	}
	return true
}

func (f *FillResponseLogic) constructAdV2(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, index int) *ad_v2.AdV2 {
	adV2 := ad_v2.NewAdV2()
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.IsCarousel {
		pandoraItem.DeliverID = uuid.NewV4().String()
	}
	adV2.ID = plutusModel.GetAdID(ctx, item)
	adV2.AdZoneID = requestCtx.GetBizContext().ZoneID
	adV2.Template = typeconv.ToPointer(plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_())
	adV2.Style = f.constructNewStyle(ctx, requestCtx, item)
	adV2.ZaAdInfo = f.getZaInfo(ctx, requestCtx, item)
	adV2.ZaAdInfoJSON = f.getZaInfoJSON(ctx, requestCtx, item)
	adV2.Canvas = f.constructCanvas(ctx, requestCtx, user, item)
	adV2.Creatives = []*ad_v2.Creative{f.constructAdV2Creative(ctx, requestCtx, user, item, adV2.GetCanvas())}
	adV2.Prefetch = f.getAdV2Prefetch(ctx, requestCtx, item)
	adV2.Expand = f.getAdV2Expand(ctx, requestCtx, user, item)
	adV2.ExperimentInfo = f.constructExperimentInfo(requestCtx)
	adV2.MobileExperiment = f.constructExperimentMobile(ctx, requestCtx, item)
	adV2.WebExperiment = f.constructExperimentWeb()
	adV2.TrafficSource = typeconv.ToPointer(plutusModel.GetIndexAd(ctx, item).GetTrafficSource())
	adV2.PartyID = typeconv.ToPointer(int64(-2))
	adV2.ProductUUID = plutusModel.GetIndexAd(ctx, item).ProductUUID
	adV2.CarouselType = pandoraItem.CreativeInfo.CarouselType
	baseMap := f.TrackGenerator.BaseMap(ctx, requestCtx, user, item, index)
	adV2.DeliverXTracks = f.TrackGenerator.DeliverX(ctx, requestCtx.GetBizContext().ZoneID, baseMap)
	adV2.DeliverTracks = f.TrackGenerator.Deliver(ctx, baseMap)
	adV2.ImpressionTracks = f.TrackGenerator.Impression(ctx, requestCtx, user, item, baseMap)
	adV2.ViewTracks = f.TrackGenerator.View(ctx, requestCtx, user, item, baseMap)
	adV2.ViewXTracks = f.TrackGenerator.ViewX(ctx, baseMap)
	adV2.ClickTracks = f.TrackGenerator.Click(ctx, requestCtx, user, item, baseMap)
	adV2.CloseTracks = f.TrackGenerator.Close(ctx, baseMap)
	adV2.DebugTracks = f.TrackGenerator.Debug(ctx, baseMap)
	adV2.ConversionTracks = f.TrackGenerator.Conversion(ctx, baseMap)
	adV2.ConversionTrackJs = f.TrackGenerator.ConversionTrackJS(ctx, requestCtx, item, adV2.ConversionTracks)
	adV2.VideoTracks = f.TrackGenerator.Video(ctx, item, baseMap)
	adV2.ExtraConversionTracks = f.TrackGenerator.AdV2ExtraConversion(ctx, requestCtx, user, item, adV2.VideoTracks)
	adV2.InteractType = typeconv.ToPointer(f.constructInteractType(item))
	adV2.BusinessExtra = typeconv.ToPointer(f.constructBusinessExtra(item))
	adV2.AdTag = f.constructAdTag(item)
	var viewAsClick *int64
	adV2.PlayClick, viewAsClick = f.TrackGenerator.PlayClick(ctx, requestCtx, item)
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch && requestCtx.GetBizContext().ZoneID != modelZone.AdZoneHotSearch {
		adV2.ViewXTracks = f.TrackGenerator.ViewAsClick(adV2.ViewXTracks, adV2.ClickTracks, viewAsClick)
	} else {
		adV2.ViewTracks = f.TrackGenerator.ViewAsClick(adV2.ViewTracks, adV2.ClickTracks, viewAsClick)
	}

	adV2.ImpressionTracks = f.TrackGenerator.ImpAsView(ctx, requestCtx, item, adV2.ImpressionTracks, adV2.ViewTracks, adV2.ViewXTracks)
	return adV2
}

func (f *FillResponseLogic) constructBusinessExtra(item *model.FrameItem) string {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	var extra = map[string]string{
		"advertiser_id": cast.ToString(item.GetBizItem().UserID),
		"ocpx_goal":     cast.ToString(pandoraItem.IndexAd.GetOcpcGoal()),
		"ocpx_status":   cast.ToString(item.GetBizItem().OcpcStatus),
		"product_uuid":  cast.ToString(pandoraItem.IndexAd.GetProductUUID()),
		"product_uid":   cast.ToString(pandoraItem.IndexAd.GetProductUID()),
		"product_name":  cast.ToString(pandoraItem.IndexAd.GetProductName()),
	}
	if tag := f.constructAdTag(item); tag != nil {
		extra["ad_tag"] = cast.ToString(*tag)
	}
	extraByte, _ := json.Marshal(extra)
	return string(extraByte)
}

func (f *FillResponseLogic) constructInteractType(item *model.FrameItem) ad_v2.InteractType {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.IndexAd == nil {
		return ad_v2.AdV2_InteractType_DEFAULT
	}
	switch pandoraItem.IndexAd.GetTargetType() {
	case creativedb.TargetTypeAndroid, creativedb.TargetTypeIOS:
		return ad_v2.InteractType_InteractTypeDownload
	case creativedb.TargetTypeLandingURL:
		return ad_v2.InteractType_InteractTypeH5
	case creativedb.TargetTypeQuickApp:
		return ad_v2.InteractType_InteractTypeQuick
	case creativedb.TargetTypeArticle:
		return ad_v2.InteractType_InteractTypeArticle
	case creativedb.TargetTypeNative:
		return ad_v2.InteractType_InteractTypeNative
	case creativedb.TargetTypeDPA:
		return ad_v2.InteractType_InteractTypeDPA
	case creativedb.TargetTypeDeeplink:
		return ad_v2.InteractType_InteractTypeDeepLink
	}
	return ad_v2.AdV2_InteractType_DEFAULT
}

func (f *FillResponseLogic) constructExperimentInfo(_ *model.FrameRequestContext) *string {
	return typeconv.ToPointer("{}")
}

func (f *FillResponseLogic) constructNewStyle(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *string {
	styles := plutusModel.GetCreativeInfo(ctx, item).Style
	if styles == nil {
		return nil
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.IsCarousel || len(pandoraItem.CarouselItems) > 0 {
		return styles.GetCarouselStyle(zoneID)
	}
	if zone.IsAppStyleZone(zoneID) {
		location := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Location
		return styles.GetNewStyle(zoneID, location)
	} else if zone.IsFrontEndStyleZoneIDs(zoneID) || zone.IsWebStyleZoneIDs(zoneID) {
		return styles.GetNewStyle(zoneID, "")
	}
	return nil
}

func (f *FillResponseLogic) getAdV2Prefetch(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *ad_v2.Prefetch {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch {
		return nil
	}

	if !requestCtx.GetBizContext().Prefetch {
		return &ad_v2.Prefetch{
			ViewInterval: prefetchAppLaunchViewInterval,
		}
	}

	return &ad_v2.Prefetch{
		StartTime:          plutusModel.GetIndexAd(ctx, item).GetStartTime(),
		EndTime:            requestCtx.GetBizContext().Timestamp.Unix() + prefetchTime,
		MaxImpressionTimes: maxImpressionTimes,
		ViewInterval:       viewInterval,
	}
}

func (f *FillResponseLogic) constructExperimentMobile(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) map[string]string {
	linkExp := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).LinkageExpInfo
	mobileExperiment := f.getMobileExperiment(ctx, requestCtx, item)
	if len(linkExp) == 0 {
		return mobileExperiment
	}
	if len(mobileExperiment) == 0 {
		return linkExp
	}

	ret := make(map[string]string, len(linkExp)+len(mobileExperiment))
	for k, v := range mobileExperiment {
		ret[k] = v
	}
	for k, v := range linkExp {
		ret[k] = v
	}
	return ret
}

func (f *FillResponseLogic) getMobileExperiment(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) map[string]string {
	if requestCtx.GetBizContext().Prefetch {
		return nil
	}
	ret := make(map[string]string, 1)
	if plutusModel.GetIndexCreative(ctx, item).GetTemplateName() == creativedb.TemplateCardAppFeedVideo {
		ret["am_ad_video"] = GetAmAdVideoExp(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdVideo)
	}
	return ret
}

func (f *FillResponseLogic) constructExperimentWeb() map[string]string {
	return map[string]string{}
}

func (f *FillResponseLogic) constructAdTag(item *model.FrameItem) *ad_v2.ADTag {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark {
		return ad_v2.ADTagPtr(ad_v2.ADTag_ADTagNext)
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).NewInstallRetarget.Mark {
		return ad_v2.ADTagPtr(ad_v2.ADTag_ADTagNewInstall)
	}
	return nil
}
