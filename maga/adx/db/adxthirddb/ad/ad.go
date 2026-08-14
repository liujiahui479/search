package ad

import (
	"context"
	"encoding/base64"
	"fmt"
	"math"
	"math/rand"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	zaProto "git.in.zhihu.com/thrift-go/za-proto"
	"github.com/chenyanchen/db"
	"github.com/gogo/protobuf/proto"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/db/rightslideconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	ctaShow     = "查看详情"
	ctaDownload = "立即下载"
	ctaDeepLink = "立即打开"
)

const (
	materialKeyImg     = "img"
	materialKeyImg2    = "img2"
	materialKeyImg3    = "img3"
	materialKeyImgV2   = "imgv2"
	materialKeyGIF     = "gif"
	materialKeyVideoID = "videoid"
	materialKeyVideoV2 = "videov2"
)

const (
	realtimeLaunchViewInterval = 600
	launchMaxViewPerAd         = 50
	launchViewInterval         = 10
)

const commercialCategory = 1
const disableInteractiveStyleVersion = "10.94.0"

var plutusStyle = map[string]string{
	"card_app_feed":                          "plutus_card_image",
	"card_app_feed_word":                     "plutus_card_word",
	"answer_recommend_app_card_small_image":  "plutus_card_small_image",
	"answer_recommend_app_card_multi_images": "plutus_card_multi_images",
	"video_app_feed":                         "plutus_card_video",
}

type rewardConfig struct {
	Rate     int   `json:"rate"`
	MaxCount int64 `json:"max_count"`
}

type Ad struct {
	encryptor               db.KV[int64, func(price int64) string]
	adxCreativeClusterRedis redis.Client
	RightSlideConfigKV      db.KV[rightslideconfig.Key, rightslideconfig.Value]
	AnimateStyleCfg         *AnimateStyle
	RewardConfig            *map[int64]*rewardConfig
}

type AnimateStyleConfig struct {
	SwitchTag        int64                   `json:"switch_tag"`
	Type             int64                   `json:"type"`
	ImageFile        string                  `json:"image_file"`
	VideoFile        string                  `json:"video_file"`
	Duration         int64                   `json:"duration"`
	Tips             string                  `json:"tips"`
	Distance         int64                   `json:"distance"`
	Delay            int64                   `json:"delay"`
	Rate             int                     `json:"rate"`
	PlatformZoneRate map[int64]map[int64]int `json:"platform_zone_ids"`
	ZoneIDs          []int64                 `json:"zone_ids"`
}

type zhihuAnimateStyleConfig struct {
	WipeStyle      *AnimateStyleConfig `json:"wipe_style"`
	RightSlide     *AnimateStyleConfig `json:"right_slide"`
	RightSlideZone []int64             `json:"right_slide_zone"`
	BlackBrand     []string            `json:"black_brand"`
}

type AnimateStyle struct {
	ZhihuConfig   *zhihuAnimateStyleConfig `json:"zhihu_config"`
	YanXuanConfig *AnimateStyleConfig      `json:"yanxuan_config"`
}

func NewAd(adxCreativeClusterRedis redis.Client, encryptor db.KV[int64, func(price int64) string], rightSlideConfigKV db.KV[rightslideconfig.Key, rightslideconfig.Value]) *Ad {
	ad := &Ad{
		encryptor:               encryptor,
		adxCreativeClusterRedis: adxCreativeClusterRedis,
		RightSlideConfigKV:      rightSlideConfigKV,
	}
	if err := apollo.Monitoring("application", "adx_animate_style", apollo.ParseAsJSON[AnimateStyle], &ad.AnimateStyleCfg); err != nil {
		log.Errorf(context.Background(), "AdV2 animate_style_rate apollo init failed: %v", err)
	}
	if err := apollo.Monitoring("application", "adx_reward_config", apollo.ParseAsJSON[map[int64]*rewardConfig], &ad.RewardConfig); err != nil {
		log.Errorf(context.Background(), "AdV2 reward_config apollo init failed: %v", err)
	}
	return ad
}

func (a *Ad) FillAd(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, bid *albert.Bid, item *model.FrameItem, thirdInfo *third.ThirdInfo, isAudit bool) {
	pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
	zoneID := adzone.AdZoneID(requestCtx.GetBizContext().ZoneID)
	pandoraItem.ThirdEncryptPrice, _ = a.encryptor.Get(ctx, thirdInfo.AdxDsp.ID)
	isTTDPDSale := a.isTTDPDSale(thirdInfo)
	pandoraItem.Category = commercialCategory
	pandoraItem.AdVerb = thirdInfo.ZhiHuTemplate.AdVerb
	pandoraItem.Template = thirdInfo.ZhiHuTemplate.Name
	pandoraItem.ID = thirdInfo.AdxOrder.ID
	pandoraItem.PartyID = thirdInfo.AdxDsp.ID
	pandoraItem.Style = typeconv.ToPointer(thirdInfo.ZhiHuTemplate.Style)
	pandoraItem.NewStyle = typeconv.ToPointer(thirdInfo.ZhiHuTemplate.NewStyle)
	pandoraItem.ClickTracks = bid.GetClickUrls()
	pandoraItem.MarketUrl = bid.GetMarketUrl()
	if zoneID == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		pandoraItem.ImpressionTracks = a.constructViewTracks(bid.GetViewUrls(), pandoraItem.ThirdEncryptPrice, isTTDPDSale, thirdInfo.AdxOrder.GetPrice())
	} else {
		pandoraItem.ViewTracks = a.constructViewTracks(bid.GetViewUrls(), pandoraItem.ThirdEncryptPrice, isTTDPDSale, thirdInfo.AdxOrder.GetPrice())
	}
	pandoraItem.ExtraConversionTracks = a.constructExtraConversionTracks(bid)
	pandoraItem.WinNoticeURL = typeconv.ToPointer(a.replaceTTDPDPrice(bid.GetWinNoticeUrl(), pandoraItem.ThirdEncryptPrice, isTTDPDSale, thirdInfo.AdxOrder.GetPrice()))
	pandoraItem.LossNoticeURL = typeconv.ToPointer(a.replaceLossURL(pandoraItem.ThirdEncryptPrice, bid.GetLossNoticeUrl(), bid.GetBidPrice(), thirdInfo.AdxDsp.ID))
	pandoraItem.Name = bid.GetAdName()
	pandoraItem.HumanAuditStatus = isAudit
	pandoraItem.Priority = thirdInfo.AdxOrder.Priority
	pandoraItem.Type = typeconv.ToPointer(adxItem.AdTypeAd)
	pandoraItem.BusinessUnit = a.businessUnit(thirdInfo.AdxDsp)
	pandoraItem.AdxDsp = thirdInfo.AdxDsp
	pandoraItem.BidPrice = typeconv.ToPointer(a.constructBidPrice(thirdInfo.AdxOrder, bid.BidPrice))
	pandoraItem.OrderBidfloor = thirdInfo.AdxOrder.GetBidFloor()
	pandoraItem.AdxOrder = thirdInfo.AdxOrder
	pandoraItem.DisplayAdvertisingTag = typeconv.ToPointer(!thirdInfo.AdxDsp.Info.GetAdvertisingFlag())
	pandoraItem.TemplateVersion = thirdInfo.ZhiHuTemplate.GetVersionThreshold(requestCtx.GetBizContext().PlatformType, int64(zoneID))
	creative := a.constructCreative(ctx, requestCtx, user, bid, thirdInfo, zoneID)
	pandoraItem.ThirdSimilarID = a.getSimilarID(creative, zoneID, thirdInfo.AdxOrder)
	pandoraItem.Creatives = []*adxItem.Creative{creative}
	if modelZone.IsRewardZone(requestCtx.GetBizContext().ZoneID) {
		pandoraItem.RewardCount = a.calculateRewardCount(pandoraItem.GetBidPrice(), int64(zoneID))
	}
	if thirdInfo.AdxDsp.ID == adxdsp.DspIDTanxGlory && thirdInfo.AdxOrder.Extension.GetExtensionAdID() > 0 {
		pandoraItem.ID = thirdInfo.AdxOrder.Extension.GetExtensionAdID()
	} else if thirdInfo.PDBThird != nil && thirdInfo.PDBThird.AdID > 0 {
		pandoraItem.ID = thirdInfo.PDBThird.AdID
	}
	if thirdInfo.AdxDsp.ID == adxdsp.DspIDTanxGlory || thirdInfo.AdxDsp.ID == adxdsp.DspIDTTanx {
		pandoraItem.IsInAppLaunch = typeconv.ToPointer(thirdInfo.ZhiHuTemplate.Info.IsInAppLaunch())
	}
	if zaAdInfo := a.adZaInfo(ctx, requestCtx, pandoraItem, false); zaAdInfo != nil {
		pandoraItem.ZaAdInfo = typeconv.ToValue(zaAdInfo)
	}
	pandoraItem.ZaAdInfoJSON = a.adZaInfo(ctx, requestCtx, pandoraItem, true)

	if adxModel.IsLaunchRealtime(int64(zoneID), requestCtx.GetBizContext().Prefetch) {
		if creative.Prefetch == nil {
			creative.Prefetch = a.prefetchSchedule(thirdInfo.AdxOrder.GetAdSchedule())
		}
		creative.Prefetch.ViewInterval = realtimeLaunchViewInterval
	}

	if adxModel.IsLaunchPrefetch(int64(zoneID), requestCtx.GetBizContext().Prefetch) {
		if creative.Prefetch == nil {
			creative.Prefetch = a.prefetchSchedule(thirdInfo.AdxOrder.GetAdSchedule())
		}
		creative.Prefetch.MaxImpressionTimes = launchMaxViewPerAd
		creative.Prefetch.ViewInterval = launchViewInterval
	}
	a.fillAppStyle(requestCtx, pandoraItem)
	a.extraHandle(requestCtx, user, pandoraItem)
}

func (a *Ad) calculateRewardCount(cost, zoneID int64) int64 {
	rewardRate, maxCount := a.getRewardRate(zoneID)
	if rewardRate == 0 {
		log.Errorf(context.Background(), "rewardRate is 0 for zoneID: %d, cost: %d", zoneID, cost)
		return 0
	}
	countFloat := float64(cost) / 100 / 1000 * float64(rewardRate) * 100
	count := int64(math.Round(countFloat))

	if count < 1 {
		count = 1
	} else if count > maxCount {
		count = maxCount
	}
	return count
}

func (a *Ad) getRewardRate(zoneID int64) (int, int64) {
	if a.RewardConfig == nil || *a.RewardConfig == nil {
		return 0, 0
	}
	rcfg := (*a.RewardConfig)[zoneID]
	if rcfg == nil {
		return 0, 0
	}
	return rcfg.Rate, rcfg.MaxCount
}

func (a *Ad) businessUnit(dsp *adxdsp.AdxDsp) assigner_engine_thrift.BusinessUnit {
	if dsp.IsBrand() {
		return assigner_engine_thrift.BusinessUnit_Brand
	}
	return assigner_engine_thrift.BusinessUnit_Third
}

func (a *Ad) constructBrandSource(bid *albert.Bid, dsp *adxdsp.AdxDsp) *string {
	if a.isHuaWeiBlockedCreative(dsp, bid.GetCreativeId()) {
		return nil
	}
	return dsp.GetAdSource()
}

func (a *Ad) constructCreative(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, bid *albert.Bid, thirdInfo *third.ThirdInfo, zoneID adzone.AdZoneID) *adxItem.Creative {
	videoInfo := a.getVideoInfo(requestCtx, bid, thirdInfo.ZhiHuTemplate)
	creative := &adxItem.Creative{
		ProtoInfo: &assigner_thrift.ProtoInfo{
			ContentType: "out_link",
		},
		ThirdCreativeID: typeconv.ToPointer(bid.CreativeId),
		ThirdTemplateID: typeconv.ToPointer(thirdInfo.ZhiHuTemplate.ID),
		ThirdIndustryID: typeconv.ToPointer(bid.GetCat()),
		LandingURL:      a.constructLanding(bid, zoneID, requestCtx.GetBizContext().PlatformType, thirdInfo.AdxDsp.ID),
		DeepURL:         typeconv.ToPointer(a.constructDeeplink(bid)),
		Brand: &adxItem.Brand{
			Source: a.constructBrandSource(bid, thirdInfo.AdxDsp),
		},
		ImageRatioExt: a.constructAdScale(bid, videoInfo, zoneID, thirdInfo.AdxOrder),
		MaskSwitch:    thirdInfo.AdxOrder.Extension.GetExtensionMaskSwitch(),
		DownloadInfo:  a.constructDownloadInfo(bid),
	}
	if creative.DownloadInfo != nil && bid.GetApp().GetDownloadUrl() != "" && bid.GetInteractType() == albert.InteractType_INTERACT_TYPE_DOWNLOAD {
		creative.AppPromotionURL = typeconv.ToPointer(bid.GetApp().GetDownloadUrl())
	}
	if bid.GetApp().GetBundle() != "" {
		creative.PackageName = typeconv.ToPointer(bid.GetApp().GetBundle())
	}

	if thirdInfo.AdxOrder.Priority <= adxorder.PriorityForBrandBoundary {
		creative.Cta = &assigner_thrift.Element{
			Value: ctaShow,
		}
		if creative.DeepURL != nil && *creative.DeepURL != "" {
			creative.Cta.Value = ctaDeepLink
		}
	}

	if adxModel.IsLaunchZone(int64(zoneID)) {
		creative.ImgFullscreen = typeconv.ToPointer(thirdInfo.ZhiHuTemplate.Info.GetFullScreen())
		creative.ImgPos = typeconv.ToPointer(int64(thirdInfo.AdxOrder.GetImagePos()))
		creative.ImgMatch = typeconv.ToPointer(int64(thirdInfo.AdxOrder.Info.GetImageMatch()))
		creative.VideoSpec = a.constructVideoSpec(videoInfo, thirdInfo, creative.ImgFullscreen)
	}
	if thirdInfo.PDBThird != nil {
		creative.ZhihuDealID = typeconv.ToPointer(thirdInfo.PDBThird.ZhDealID)
	}

	if thirdInfo.AdxDsp.ID == adxdsp.DspIDTanxGlory || thirdInfo.AdxDsp.ID == adxdsp.DspIDTTanx {
		intelSplice := thirdInfo.AdxOrder.Extension.GetExtensionIntelSplice()
		if intelSplice != nil && typeconv.ToValue(intelSplice) {
			creative.IntelSplice = intelSplice

			creative.PrefetchGroupKey = typeconv.ToPointer(a.packagePrefetchGroupKey(bid.GetAdId(), bid.GetCampaignTime()))
		}

		if requestCtx.GetBizContext().Prefetch && bid.GetCampaignTime() > 0 {
			start := bid.GetCampaignTime()
			end := start + 86400
			creative.Prefetch = a.prefetchSchedule(start, end)
		}
	}
	creative = a.assetSpec(ctx, requestCtx, bid, creative, videoInfo, thirdInfo)
	creative.WeChatDeepLink = typeconv.ToPointer(a.constructWechatLink(bid))
	creative.AnimateStyleConfig = a.constructAnimateStyle(ctx, requestCtx, user, videoInfo != nil && videoInfo.GetUrl() != "")
	if creative.AnimateStyleConfig != nil {
		switch creative.AnimateStyleConfig.GetType() {
		case 1:
			creative.AnimateStyleType = 1
		case 3:
			creative.AnimateStyleType = 3
		}
	}
	return creative
}

func (a *Ad) constructDownloadInfo(bid *albert.Bid) *ad_v2.DownloadInfo {
	if bid.GetInteractType() != albert.InteractType_INTERACT_TYPE_DOWNLOAD || bid.GetApp() == nil {
		return nil
	}
	return &ad_v2.DownloadInfo{
		AppPrivacyURL:     typeconv.ToPointer(bid.GetApp().GetPrivacyUrl()),
		AppPermissionsURL: typeconv.ToPointer(bid.GetApp().GetPermissionUrl()),
		AppVersion:        typeconv.ToPointer(bid.GetApp().GetVersion()),
		Developer:         typeconv.ToPointer(bid.GetApp().GetDeveloperName()),
		AppName:           typeconv.ToPointer(bid.GetApp().GetName()),
	}
}

func (a *Ad) fillAdStyle(ad *adxItem.Item) *string {
	if ad.Style != nil && len(typeconv.ToValue(ad.Style)) > 0 {
		return nil
	}
	style := plutusStyle[ad.Template]
	if len(style) > 0 {
		return typeconv.ToPointer(style)
	}
	return nil
}

func (a *Ad) fillAppStyle(requestCtx *model.FrameRequestContext, ad *adxItem.Item) {
	style := a.fillAdStyle(ad)
	if style != nil {
		ad.Style = style
	}
	var appStyle string
	if sy, ok := requestCtx.GetBizContext().Headers["x-ad-styles"]; ok {
		appStyle = sy
	}
	if sy, ok := requestCtx.GetBizContext().Headers["X-Ad-Styles"]; ok {
		appStyle = sy
	}
	if len(appStyle) > 0 {
		ad.MobileExperiment = map[string]string{}
		ad.WebExperiment = map[string]string{}
		ad.ExperimentInfo = typeconv.ToPointer("{}")
	}
}

func (a *Ad) adZaInfo(ctx context.Context, requestCtx *model.FrameRequestContext, ad *adxItem.Item, jsonFlag bool) *string {
	adInfo := &zaProto.AdInfo{
		AdId:      typeconv.ToPointer(ad.ID),
		AdZoneId:  typeconv.ToPointer(requestCtx.GetBizContext().ZoneID),
		Category:  typeconv.ToPointer(strconv.FormatInt(ad.Category, 10)),
		Version:   typeconv.ToPointer(requestCtx.GetBizContext().ClientVersion),
		Timestamp: typeconv.ToPointer(float32(requestCtx.GetBizContext().Timestamp.Unix())),
	}

	pvID := requestCtx.GetCommonContext().RequestId()
	if jsonFlag {
		data, err := json.Marshal(adInfo)
		if err != nil {
			log.Errorf(ctx, "[%s] za_info json marshaling error: %s", pvID, err.Error())
			return nil
		}
		result := string(data)
		return typeconv.ToPointer(result)
	}

	data, err := proto.Marshal(adInfo)
	if err != nil {
		log.Errorf(ctx, "[%s] za_info proto marshaling error: %s", pvID, err.Error())
		return nil
	}
	result := base64.StdEncoding.EncodeToString(data)
	return typeconv.ToPointer(result)
}

func (a *Ad) isTTDPDSale(thirdInfo *third.ThirdInfo) bool {
	if !thirdInfo.AdxDsp.IsTTDDSP() {
		return false
	}
	if thirdInfo.AdxOrder.GetPrice() == 0 {
		return false
	}
	return thirdInfo.AdxOrder.GetSaleType() == adxorder.SaleTypePD || thirdInfo.AdxOrder.GetSaleType() == adxorder.SaleTypePDB
}

func (a *Ad) constructBidPrice(adxOrder *adxorder.AdxOrder, bidPrice int64) int64 {
	if adxOrder.GetSaleType() == adxorder.SaleTypeRTB {
		return bidPrice
	}
	return adxOrder.GetPrice()
}

func (a *Ad) prefetchSchedule(start, end int64) *assigner_thrift.Prefetch {
	if start == 0 {
		start = time.Now().Unix() - 86400
	}
	if end == 0 || end > time.Now().Unix()+7*86400 {
		end = time.Now().Unix() + 7*86400
	}
	return &assigner_thrift.Prefetch{
		StartTime: start,
		EndTime:   end,
	}
}

func (a *Ad) constructVideoSpec(videoInfo *albert.Video, thirdInfo *third.ThirdInfo, isImgFullscreen *bool) *ad_v2.VideoSpec {
	if videoInfo == nil {
		return nil
	}
	return &ad_v2.VideoSpec{
		PlayDuration: typeconv.ToPointer(thirdInfo.ZhiHuTemplate.Info.GetVideoPlayDuration()),
		FullScreen:   isImgFullscreen,
		SoftDecoding: thirdInfo.AdxDsp.Info.GetSoftDecoding(),
	}
}

func (a *Ad) isThirdFeedZone(zoneID adzone.AdZoneID) bool {
	switch zoneID {
	case adzone.AdZoneID_ADZONE_APP_FEED, adzone.AdZoneID_ADZONE_APP_QUESTION_FEED, adzone.AdZoneID_ADZONE_APP_ANSWER_NEW_BIG, adzone.AdZoneID_ADZONE_APP_ARTICLE_BOTTOM:
		return true
	}
	return false
}

func (a *Ad) constructAdScale(bid *albert.Bid, videoInfo *albert.Video, zoneID adzone.AdZoneID, order *adxorder.AdxOrder) *assigner_thrift.ImageRatio {
	imageRatio := &assigner_thrift.ImageRatio{}
	if order.GetSaleType() == adxorder.SaleTypeRTB && a.isThirdFeedZone(zoneID) {
		return &assigner_thrift.ImageRatio{
			Width:  16,
			Height: 9,
		}
	}

	if bid.GetAdScale().GetWidth() > 0 && bid.GetAdScale().GetHeight() > 0 {
		imageRatio.Width = bid.GetAdScale().GetWidth()
		imageRatio.Height = bid.GetAdScale().GetHeight()
	}
	if imageRatio.Width > 0 && imageRatio.Height > 0 && !adxModel.IsLaunchZone(int64(zoneID)) {
		return imageRatio
	}
	if videoInfo != nil && videoInfo.GetWidth() > 0 && videoInfo.GetHeight() > 0 {
		imageRatio.Width = videoInfo.GetWidth()
		imageRatio.Height = videoInfo.GetHeight()
		return imageRatio
	}
	imgInfo := a.getImageFirstValue(bid, materialKeyImg)
	if imgInfo != nil && imgInfo.GetWidth() > 0 && imgInfo.GetHeight() > 0 {
		imageRatio.Width = imgInfo.GetWidth()
		imageRatio.Height = imgInfo.GetHeight()
		return imageRatio
	}

	if imageRatio.Width == 0 || imageRatio.Height == 0 {
		return nil
	}
	return imageRatio
}

func (a *Ad) getVideoFirstValue(bid *albert.Bid, key string) *albert.Video {
	if len(bid.GetMaterial().GetVideos()) == 0 {
		return nil
	}
	for _, video := range bid.GetMaterial().GetVideos() {
		if video == nil {
			continue
		}
		if video.Key == key {
			return video
		}
	}
	return nil
}

func (a *Ad) constructLanding(bid *albert.Bid, zoneID adzone.AdZoneID, platform, dspID int64) string {

	if bid.GetApp().GetDownloadUrl() != "" && platform == modelContext.PlatformTypeIOS && bid.GetInteractType() == albert.InteractType_INTERACT_TYPE_DOWNLOAD {
		if strings.HasPrefix(bid.GetApp().GetDownloadUrl(), "https://itunes.apple.com") || strings.HasPrefix(bid.GetApp().GetDownloadUrl(), "https://apps.apple.com/") {
			return bid.GetApp().GetDownloadUrl()
		}
	}
	if bid.GetLandingUrl() != "" {
		return bid.GetLandingUrl()
	}

	if bid.GetApp().GetDownloadUrl() != "" && bid.GetInteractType() == albert.InteractType_INTERACT_TYPE_DOWNLOAD && dspID == adxdsp.DspIDKuaiShou && zoneID != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return bid.GetApp().GetDownloadUrl()
	}
	return ""
}

func (a *Ad) packagePrefetchGroupKey(adID string, campTime int64) string {
	campaignDate := time.Unix(campTime, 0).Format("20060102")
	if campTime == 0 {
		campaignDate = time.Now().Format("20060102")
	}
	return fmt.Sprintf("%s_%s", adID, campaignDate)
}

func (a *Ad) constructDeeplink(bid *albert.Bid) string {
	dp := bid.GetDeeplink()
	if dp != "" {
		return dp
	}
	return a.constructWechatLink(bid)
}

func (a *Ad) constructWechatLink(bid *albert.Bid) string {
	if bid.GetWechatAppId() == "" || bid.GetWechatAppPath() == "" {
		return ""
	}
	edWxPath := url.QueryEscape(bid.GetWechatAppPath())
	return fmt.Sprintf("zhihu2wechat://gotowechat?id=%s&path=%s&type=0", bid.GetWechatAppId(), edWxPath)
}

func (a *Ad) constructCoupon(bid *albert.Bid) *ad_v2.Coupon {
	if bid.Coupon == nil {
		return nil
	}
	return &ad_v2.Coupon{
		MinimumSpend: &bid.Coupon.MinimumSpend,
		FaceValue:    &bid.Coupon.FaceValue,
	}
}

func (a *Ad) constructAnimateStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, isVideo bool) *ad_v2.AnimateStyleConfig {
	if adxContext.AdxContext(requestCtx.GetBizContext().Pandora).IsMaxAnimateStyleFreq {
		statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.max_freq", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return nil
	}
	ani := a.getAnimateStyle(ctx, requestCtx, user)
	if ani == nil {
		return nil
	}
	asc := &ad_v2.AnimateStyleConfig{
		SwitchTag: typeconv.ToPointer(ani.SwitchTag),
		Type:      typeconv.ToPointer(ani.Type),
		File:      typeconv.ToPointer(ani.ImageFile),
		Duration:  typeconv.ToPointer(ani.Duration),
		Tips:      typeconv.ToPointer(ani.Tips),
		Distance:  typeconv.ToPointer(ani.Distance),
		Delay:     typeconv.ToPointer(ani.Delay),
	}
	if isVideo {
		asc.File = typeconv.ToPointer(ani.VideoFile)
	}
	return asc
}

func adxRightSlideAnimateStyleConfig(selected rightslideconfig.Value) *AnimateStyleConfig {
	params := selected.Params
	return &AnimateStyleConfig{
		SwitchTag:        params.SwitchTag,
		Type:             params.Type,
		ImageFile:        params.ImageFile,
		VideoFile:        params.VideoFile,
		Duration:         params.Duration,
		Tips:             params.Tips,
		Distance:         params.Distance,
		Delay:            params.Delay,
		Rate:             selected.Rate,
		PlatformZoneRate: selected.PlatformZoneRate,
		ZoneIDs:          selected.ZoneIDs,
	}
}

func (a *Ad) getZhihuAnimateStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *AnimateStyleConfig {
	if a.AnimateStyleCfg.ZhihuConfig == nil {
		statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.apollo_empty", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return nil
	}
	zhihuConfig := a.AnimateStyleCfg.ZhihuConfig
	deviceBrand := user.GetBizUser().DeviceInfo.Brand

	if len(zhihuConfig.BlackBrand) > 0 && slices.Contains(zhihuConfig.BlackBrand, strings.ToLower(deviceBrand)) {
		statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.black_brand", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return nil
	}

	switch adxContext.AdxContext(requestCtx.GetBizContext().Pandora).ExpAnimateStyleType {
	case 3:
		versionCode := requestCtx.GetBizContext().Headers["versioncode"]

		if versionCode == "29007" || versionCode == "29009" {
			statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.version_code", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return nil
		}
		if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.90.0") {
			statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.client_version", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return nil
		}
		if a.RightSlideConfigKV == nil {
			return zhihuConfig.RightSlide
		}
		selected, err := a.RightSlideConfigKV.Get(ctx, rightslideconfig.Key{
			Platform:   requestCtx.GetBizContext().PlatformType,
			AppVersion: requestCtx.GetBizContext().ClientVersion,
		})
		if err != nil {
			statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.right_slide_config.zone.%d.app.%d.fallback", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return zhihuConfig.RightSlide
		}
		statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.right_slide_config.zone.%d.app.%d.%s", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType, selected.VersionGroup))
		return adxRightSlideAnimateStyleConfig(selected)
	case 1:
		if version.Compare(requestCtx.GetBizContext().ClientVersion, disableInteractiveStyleVersion) {
			statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.high_version", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return nil
		}
		return zhihuConfig.WipeStyle
	default:
		return nil
	}
}

func (a *Ad) getAnimateStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *AnimateStyleConfig {
	if a.AnimateStyleCfg == nil {
		return nil
	}
	var ani *AnimateStyleConfig
	switch requestCtx.GetBizContext().AppType {
	case modelContext.APPTypeLite, modelContext.APPTypeYanYan:
		ani = a.AnimateStyleCfg.YanXuanConfig
	default:
		ani = a.getZhihuAnimateStyle(ctx, requestCtx, user)
		if ani == nil {
			return nil
		}
	}
	rate := a.getPlatformZoneRate(requestCtx, ani)
	if rate == 0 || rand.Intn(text.N100) > rate {
		return nil
	}
	return ani
}

func (a *Ad) getPlatformZoneRate(requestCtx *model.FrameRequestContext, ani *AnimateStyleConfig) int {
	if ani == nil {
		return 0
	}
	if !slices.Contains(ani.ZoneIDs, requestCtx.GetBizContext().ZoneID) {
		statsd.Increment(fmt.Sprintf("ad-assigner.animate_style.filter.zone.%d.app.%d.zone_id", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return 0
	}
	if len(ani.PlatformZoneRate) == 0 || len(ani.PlatformZoneRate[requestCtx.GetBizContext().PlatformType]) == 0 {
		return ani.Rate
	}
	zoneRate, ok := ani.PlatformZoneRate[requestCtx.GetBizContext().PlatformType][requestCtx.GetBizContext().ZoneID]
	if !ok {
		return ani.Rate
	}
	return zoneRate
}
