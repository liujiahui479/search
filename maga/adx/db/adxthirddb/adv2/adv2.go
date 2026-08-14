package adv2

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/tools/util"
	"github.com/apache/thrift/lib/go/thrift"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/adv2/format"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/db/adxctradjdb"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

type LaunchDynamicConfig struct {
	Platform    int64                `json:"platform"`
	Template    int64                `json:"template"`
	SkipButton  *ad_v2.UISkipButton  `json:"ui_skip_button"`
	ClickButton *ad_v2.UIClickButton `json:"ui_click_button"`
	AdTag       *ad_v2.UIAdTag       `json:"ui_ad_tag"`
}

const (
	animateStyleRubbing         = 1
	animateStyleRightSlide      = 3
	onlyRightSlideStyleVersion  = "10.94.0"
	quickBackJumpPDDspWhiteList = "QUICK_BACK_JUMP_PD_DSP_WHITE_LIST"
)

type AdV2 struct {
	interactKV                  db.KV[string, int64]
	videoBoardKV                db.KV[int64, *video_board_thrift.VideoMeta]
	launchDynamicMap            map[string]*LaunchDynamicConfig
	CtrAdjRuleKV                *adxctradjdb.MysqlKV
	GloryPDSwipBlackList        *[]string
	QuickBackJumpPDDspWhiteList *[]int64
	DeepLinkSchemePackageMap    *map[string]string
}

func NewAdv2(interactKV db.KV[string, int64], videoBoardKV db.KV[int64, *video_board_thrift.VideoMeta], ctrAdjRuleKV *adxctradjdb.MysqlKV, launchDynamics string) *AdV2 {
	av2 := &AdV2{
		interactKV:       interactKV,
		videoBoardKV:     videoBoardKV,
		CtrAdjRuleKV:     ctrAdjRuleKV,
		launchDynamicMap: parseLaunchDynamicUI(launchDynamics),
	}
	if err := apollo.Monitoring("application", "SWIP_BLACK_LIST", apollo.ParseAsJSON[[]string], &av2.GloryPDSwipBlackList); err != nil {
		log.Fatalf(context.Background(), "AdV2 SWIP_BLACK_LIST apollo init failed: %v", err)
	}
	if err := apollo.Monitoring("application", quickBackJumpPDDspWhiteList, apollo.ParseAsJSON[[]int64], &av2.QuickBackJumpPDDspWhiteList); err != nil {
		log.Fatalf(context.Background(), "AdV2 %s apollo init failed: %v", quickBackJumpPDDspWhiteList, err)
	}
	if err := apollo.Monitoring("application", "deeplink_scheme_package_map", apollo.ParseAsJSON[map[string]string], &av2.DeepLinkSchemePackageMap); err != nil {
		log.Fatalf(context.Background(), "AdV2 deeplink_scheme_package_map apollo init failed: %v", err)
	}
	return av2
}

const (
	DynamicEffectFlipClick = 4
	Open                   = 1
)

func (a *AdV2) FillAdV2(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, pandoraItem *adxItem.Item, thirdInfo *third.ThirdInfo) error {
	if len(pandoraItem.Creatives) == 0 {
		return errors.New("item creative is nil")
	}
	trackReplace := newTrackReplace(requestCtx, user)
	bizContext := requestCtx.GetBizContext()
	ctime, clickCnt := a.constructAdInteract(ctx, adzone.AdZoneID(bizContext.ZoneID), thirdInfo.AdxDsp.System, thirdInfo.AdxOrder.DealID)
	creative := pandoraItem.Creatives[0]
	if creative.LandingURL != "" {
		creative.LandingURL = typeconv.ToValue(trackReplace.ReplaceThirdURL(typeconv.ToPointer(creative.LandingURL)))
		creative.DeepURL = trackReplace.ReplaceThirdURL(creative.DeepURL)
		creative.WeChatDeepLink = trackReplace.ReplaceThirdURL(creative.WeChatDeepLink)
	}
	bc, err := a.constructCreativeV2(ctx, requestCtx, user, creative, thirdInfo, pandoraItem.ID, ctime, clickCnt)
	if err != nil {
		return err
	}
	adV2 := &ad_v2.AdV2{
		ID:               pandoraItem.ID,
		AdZoneID:         bizContext.ZoneID,
		Template:         typeconv.ToPointer(pandoraItem.Template),
		VideoTracks:      pandoraItem.VideoTracks,
		ZaAdInfo:         pandoraItem.ZaAdInfo,
		ZaAdInfoJSON:     pandoraItem.ZaAdInfoJSON,
		ViewXTracks:      make([]string, 0),
		PartyID:          typeconv.ToPointer(adxItem.PartyIDThird),
		Prefetch:         a.constructPrefetch(creative.Prefetch),
		ExperimentInfo:   pandoraItem.ExperimentInfo,
		MobileExperiment: pandoraItem.MobileExperiment,
		DspName:          typeconv.ToPointer(thirdInfo.AdxDsp.Name),
		Creatives:        []*ad_v2.Creative{bc},
		Expand:           a.constructExpand(requestCtx.GetBizContext().ZoneID, pandoraItem),
		BidPrice:         a.constructAdBidPrice(requestCtx, thirdInfo.AdxOrder, pandoraItem.BidPrice),
	}
	style := a.fillAdV2Style(pandoraItem, thirdInfo.PDBThird, thirdInfo.AdxOrder, bizContext.ZoneID, bizContext.Location)
	if style != nil && typeconv.ToValue(style) != "" {
		adV2.Style = style
	}
	if thirdInfo.AdxDsp.IsBrand() {
		adV2.PartyID = typeconv.ToPointer(adxItem.PartyIDGlory)
	}
	if a.isPutTracks(bizContext.Prefetch, creative.IntelSplice) {
		adV2.ImpressionTracks = pandoraItem.ImpressionTracks
		adV2.ViewTracks = trackReplace.ReplaceThirdUrls(pandoraItem.ViewTracks)
		adV2.ClickTracks = trackReplace.ReplaceThirdUrls(pandoraItem.ClickTracks)
		adV2.CloseTracks = pandoraItem.CloseTracks
		adV2.EffectTracks = pandoraItem.EffectTracks
		adV2.DebugTracks = pandoraItem.DebugTracks
		adV2.ConversionTracks = trackReplace.ReplaceThirdUrls(pandoraItem.ConversionTracks)
		adV2.ExtraConversionTracks = pandoraItem.ExtraConversionTracks
	}
	var factBidPrice *float64
	if pandoraItem.BidPrice != nil {
		factBidPrice = typeconv.ToPointer(float64(typeconv.ToValue(pandoraItem.BidPrice)) / 1000)
	}
	pandoraItem.NewAd = &assigner_engine_thrift.Ad2{
		AdsV2:          []*ad_v2.AdV2{adV2},
		PvID:           requestCtx.GetCommonContext().RequestId(),
		Ecpm:           pandoraItem.BidPrice,
		Priority:       typeconv.ToPointer(pandoraItem.Priority),
		Type:           typeconv.ToPointer(adxItem.AdTypeAd),
		BusinessUnit:   typeconv.ToPointer(pandoraItem.BusinessUnit),
		FactBidPrice:   factBidPrice,
		DeliverXTracks: pandoraItem.HTTPDeliverXTracks,
	}
	return nil
}

func (a *AdV2) constructAdBidPrice(requestCtx *model.FrameRequestContext, adxOrder *adxorder.AdxOrder, ecpm *int64) *int64 {
	if ecpm == nil || *ecpm == 0 {
		return nil
	}
	if adxOrder.GetSaleType() == adxorder.SaleTypeRTB {
		return ecpm
	}

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch || requestCtx.GetBizContext().Prefetch {
		return nil
	}
	return nil
}

func (a *AdV2) fillAdV2Style(pandoraItem *adxItem.Item, pdbThird *adxItem.PDBThird, adxOrder *adxorder.AdxOrder, zoneID int64, location string) *string {
	if pdbThird != nil && pdbThird.NewStyle != nil && pdbThird.NewStyle.DefaultValue != "" {
		return typeconv.ToPointer(pdbThird.NewStyle.DefaultValue)
	}
	if style := a.getPDStyle(adxOrder, zoneID, location); style != "" {
		return typeconv.ToPointer(style)
	}
	style := pandoraItem.NewStyle
	if style != nil && typeconv.ToValue(style) == "" {
		return pandoraItem.Style
	}
	if style == nil {
		return pandoraItem.Style
	}
	return style
}

func (a *AdV2) getPDStyle(adxOrder *adxorder.AdxOrder, zoneID int64, location string) string {
	extensionInfo := adxOrder.Extension
	if extensionInfo == nil || extensionInfo.NewStyle == nil {
		return ""
	}
	originalStyle := extensionInfo.NewStyle
	styleTmp := originalStyle.DefaultValue
	switch adzone.AdZoneID(zoneID) {
	case adzone.AdZoneID_ADZONE_APP_FEED:
		if location == assigner_thrift.FEED_RECOMMED && originalStyle.GetRecommend() != "" {
			styleTmp = originalStyle.GetRecommend()
		}
		if location == assigner_thrift.FEED_FOLLOW && originalStyle.GetFollow() != "" {
			styleTmp = originalStyle.GetFollow()
		}
	case adzone.AdZoneID_ADZONE_APP_QUESTION_FEED:
		if originalStyle.GetQuestion() != "" {
			styleTmp = originalStyle.GetQuestion()
		}
	case adzone.AdZoneID_ADZONE_APP_ANSWER_NEW_BIG:
		if originalStyle.GetAnswer() != "" {
			styleTmp = originalStyle.GetAnswer()
		}
	case adzone.AdZoneID_ADZONE_APP_ARTICLE_BOTTOM:
		if originalStyle.GetArticle() != "" {
			styleTmp = originalStyle.GetArticle()
		}
	}
	return styleTmp
}

func (a *AdV2) constructAdInteract(ctx context.Context, zoneID adzone.AdZoneID, system, dealID int64) (ctime, clickCnt *string) {
	if zoneID != adzone.AdZoneID_ADZONE_APP_FEED && zoneID != adzone.AdZoneID_ADZONE_APP_QUESTION_FEED {
		return
	}
	if dealID == 0 {
		return
	}

	if system != adxdsp.SystemPlutus && system != adxdsp.SystemDream {
		return
	}
	ctime = typeconv.ToPointer("8 小时前")
	key := fmt.Sprintf("ad-adx:deal-his:%d", dealID)
	v, err := a.interactKV.Get(ctx, key)
	if err != nil {
		log.Errorf(ctx, "interact db get error %s key:%s", err, key)
	}
	if v < format.N1W && zoneID == adzone.AdZoneID_ADZONE_APP_QUESTION_FEED {
		v += format.N1W + 1000
	}
	return ctime, format.ParseClickCnt(v)
}

func (a *AdV2) constructExpand(zoneID int64, item *adxItem.Item) *ad_v2.Expand {
	expand := &ad_v2.Expand{
		DisplayAdvertisingTag: typeconv.ToPointer(true),
		IsCdnSpeeding:         item.IsSpeeding,
		CdnMap:                item.CdnMap,
		IsNewWebview:          item.IsNewWebview,
		LandPrefetch:          true,
	}
	if modelZone.IsRewardZone(zoneID) {
		if expand.Extra == nil {
			expand.Extra = make(map[string]string)
		}
		expand.Extra["view_duration"] = "5"
		expand.Extra["reward_count"] = cast.ToString(item.RewardCount)
	}
	if len(item.Creatives) > 0 {
		expand.DownloadInfo = item.Creatives[0].DownloadInfo
	}
	if item.IsInAppLaunch != nil {
		if expand.Extra == nil {
			expand.Extra = make(map[string]string)
		}
		if typeconv.ToValue(item.IsInAppLaunch) {
			expand.Extra["isinapplaunch"] = "true"
		} else {
			expand.Extra["isinapplaunch"] = "false"
		}
	}
	if item.DisplayAdvertisingTag != nil {
		expand.DisplayAdvertisingTag = item.DisplayAdvertisingTag
	}
	if item.MarketUrl != "" {
		expand.MarketDeepLink = typeconv.ToPointer(item.MarketUrl)
		expand.IsApkMarketDirect = typeconv.ToPointer(true)
	}
	return expand
}

func (a *AdV2) constructPrefetch(prefetch *assigner_thrift.Prefetch) *ad_v2.Prefetch {
	if prefetch == nil {
		return nil
	}
	return &ad_v2.Prefetch{
		StartTime:          prefetch.StartTime,
		EndTime:            prefetch.EndTime,
		MaxImpressionTimes: prefetch.MaxImpressionTimes,
		ViewInterval:       prefetch.ViewInterval,
	}
}

func (a *AdV2) constructCreativeV2(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, creative *adxItem.Creative, thirdInfo *third.ThirdInfo, adID int64, ctime, clickCnt *string) (*ad_v2.Creative, error) {
	adV2Creative := &ad_v2.Creative{
		ID:             typeconv.ToPointer(adID),
		FactCtr:        typeconv.ToPointer(float64(-1)),
		FactCvr:        typeconv.ToPointer(float64(-1)),
		VideoInfo:      creative.VideoData,
		ThirdSdkInfo:   creative.ThirdSDKInfo,
		CreateTimeText: ctime,
		ViewNumText:    clickCnt,
	}
	if creative.VideoID != nil && typeconv.ToValue(creative.VideoID) > 0 {
		video, err := a.videoBoardKV.Get(ctx, typeconv.ToValue(creative.VideoID))
		if video == nil {
			return nil, fmt.Errorf("video not found: %d err:%s", typeconv.ToValue(creative.VideoID), err)
		}
		adV2Creative.VideoInfo = a.constructVideoMeta(video)
	}

	if creative.VideoData != nil {
		adV2Creative.VideoInfo = creative.VideoData
	}
	if creative.ProtoInfo != nil {
		adV2Creative.ProtoInfo = ad_v2.NewProtoInfo()
		adV2Creative.ProtoInfo.ContentType = creative.ProtoInfo.ContentType
	}
	a.constructAdV2Asset(requestCtx, user, creative, adV2Creative, thirdInfo)

	if creative.VideoSpec != nil {
		adV2Creative.Asset.VideoSpec = creative.VideoSpec
	}
	if adxModel.IsNext(requestCtx.GetBizContext().ZoneID) && adV2Creative.GetID() == 0 {
		if adID == 0 {

			adV2Creative.ID = util.NewInt64(1)
		} else {
			adV2Creative.ID = util.NewInt64(adID)
		}
	}
	return adV2Creative, nil
}

func (a *AdV2) constructAdV2Asset(requestCtx *model.FrameRequestContext, user *model.FrameUser, creative *adxItem.Creative, adV2Creative *ad_v2.Creative, thirdInfo *third.ThirdInfo) {
	platformType := requestCtx.GetBizContext().PlatformType
	clientVersion := requestCtx.GetBizContext().ClientVersion
	zoneID := requestCtx.GetBizContext().ZoneID
	adV2Creative.Asset = &ad_v2.Asset{
		Desc:            creative.Description,
		Imgs:            make([]string, 0),
		ImgPosition:     creative.ImgPos,
		ImgMatch:        creative.ImgMatch,
		ImgFullScreen:   creative.ImgFullscreen,
		Gif:             creative.GifImage,
		LandingURL:      creative.LandingURL,
		DeepURL:         creative.DeepURL,
		VideoSpec:       creative.VideoSpec,
		MaskSwitch:      creative.MaskSwitch,
		AppPromotionURL: creative.AppPromotionURL,
		PackageName:     creative.PackageName,
	}
	if creative.Brand != nil {
		adV2Creative.Asset.BrandName = creative.Brand.Name
		adV2Creative.Asset.BrandLogo = creative.Brand.Logo
		adV2Creative.Asset.AdSource = creative.Brand.Source
		if adzone.AdZoneID(zoneID) == adzone.AdZoneID_ADZONE_APP_FEED && adV2Creative.Asset.GetAdSource() == adV2Creative.Asset.GetBrandName() {
			adV2Creative.Asset.AdSource = nil
		}
	}
	if creative.Title != nil {
		adV2Creative.Asset.Title = typeconv.ToValue(creative.Title)
	}
	if creative.TitleHighLight != nil {
		adV2Creative.Asset.Title = typeconv.ToValue(creative.TitleHighLight)
	}
	if creative.DescriptionHighLight != nil {
		adV2Creative.Asset.Desc = creative.DescriptionHighLight
	}
	if creative.Image != nil {
		adV2Creative.Asset.Imgs = append(adV2Creative.Asset.Imgs, typeconv.ToValue(creative.Image))
	}
	if creative.ImageBottom != nil {
		adV2Creative.Asset.Imgs = append(adV2Creative.Asset.Imgs, typeconv.ToValue(creative.ImageBottom))
	}
	for _, img := range creative.Gallery {
		adV2Creative.Asset.Imgs = append(adV2Creative.Asset.Imgs, img.URL)
	}
	if len(adV2Creative.Asset.GetImgs()) > 0 {
		adV2Creative.Asset.ImgSize = typeconv.ToPointer(int64(len(adV2Creative.Asset.GetImgs())))
	}
	if creative.Cta != nil {
		adV2Creative.Asset.Cta = typeconv.ToPointer(creative.Cta.Value)
	}
	if creative.ImageRatioExt != nil {
		adV2Creative.Asset.ImageRatioExtra = ad_v2.NewImageRatio()
		adV2Creative.Asset.ImageRatioExtra.Height = creative.ImageRatioExt.Height
		adV2Creative.Asset.ImageRatioExtra.Width = creative.ImageRatioExt.Width
	}
	if creative.IntelSplice != nil {
		adV2Creative.Asset.IntelSplice = creative.IntelSplice
		adV2Creative.Asset.PrefetchGroupKey = creative.PrefetchGroupKey
	}
	if creative.Coupon != nil {
		adV2Creative.Asset.Coupon = creative.Coupon
	}

	if thirdInfo.PDBThird != nil {
		a.setPDBAsset(adV2Creative.Asset, adV2Creative, thirdInfo.PDBThird, zoneID, platformType)
	} else {
		a.setDefaultAsset(adV2Creative.Asset, adV2Creative, thirdInfo.AdxOrder, platformType, clientVersion, zoneID, thirdInfo.AdxDsp.ID, thirdInfo.AdxDsp.System)
	}
	if thirdInfo.AdxDsp.System == adxdsp.SystemPlutus || thirdInfo.AdxDsp.System == adxdsp.SystemDream {
		adV2Creative.Asset.AnimateStyleConfig = creative.AnimateStyleConfig
	}
	if thirdInfo.AdxDsp.System == adxdsp.SystemGlory {
		if adV2Creative.Asset.AnimateStyleConfig != nil && adV2Creative.Asset.AnimateStyleConfig.GetType() == animateStyleRubbing {
			if a.GloryPDSwipBlackList != nil && slices.Contains(*a.GloryPDSwipBlackList, user.GetBizUser().DeviceInfo.Brand) {
				newAnimateStyle := *adV2Creative.Asset.AnimateStyleConfig
				adV2Creative.Asset.AnimateStyleConfig = &newAnimateStyle
				adV2Creative.Asset.AnimateStyleConfig.SwitchTag = thrift.Int64Ptr(0)
			}
		}
	}

	if adV2Creative.Asset.AnimateStyleConfig != nil && adV2Creative.Asset.AnimateStyleConfig.GetType() != animateStyleRightSlide {
		if version.Compare(requestCtx.GetBizContext().ClientVersion, onlyRightSlideStyleVersion) {
			adV2Creative.Asset.AnimateStyleConfig = nil
		}
	}

	if adV2Creative.Asset.AnimateStyleConfig != nil && adV2Creative.Asset.AnimateStyleConfig.GetType() == animateStyleRightSlide {
		if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.90.0") || user.GetBizUser().DeviceInfo.VersionCode == "29007" || user.GetBizUser().DeviceInfo.VersionCode == "29009" {
			adV2Creative.Asset.AnimateStyleConfig = nil
		}
	}

	if creative.GetWeChatDeepLink() != "" {
		adV2Creative.Asset.DeepLinkUrls = []string{creative.GetDeepURL(), creative.GetWeChatDeepLink()}
	}

	a.fillIsNewJump(adV2Creative.Asset, requestCtx, user, thirdInfo)
	a.fillPackageNameFromDeepLink(adV2Creative.Asset, platformType)
}

func (a *AdV2) fillIsNewJump(asset *ad_v2.Asset, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) {
	if asset == nil {
		return
	}
	if requestCtx == nil || requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid {
		return
	}
	if keepBrandNewJumpEnabled(thirdInfo) {
		asset.IsNewJump = typeconv.ToPointer(true)
		return
	}
	if a == nil || a.CtrAdjRuleKV == nil || user == nil || thirdInfo == nil || thirdInfo.AdxDsp == nil {
		return
	}
	bizCtx := requestCtx.GetBizContext()
	dspID := int64(0)
	if thirdInfo.AdxOrder != nil {
		dspID = thirdInfo.AdxOrder.DspID
	}
	matchCtx := adxctradjdb.MatchContext{
		ZoneID:      bizCtx.ZoneID,
		ChannelID:   bizCtx.ChannelID,
		Platform:    bizCtx.PlatformType,
		AppType:     bizCtx.AppType,
		CityCode:    bizCtx.CityCode,
		DeviceBrand: user.GetBizUser().DeviceInfo.Brand,
		DspID:       dspID,
		AppVersion:  bizCtx.ClientVersion,
		Now:         time.Now(),
	}
	if a.CtrAdjRuleKV.MatchNewJump(matchCtx) {
		asset.IsNewJump = typeconv.ToPointer(true)
	}
}

func keepBrandNewJumpEnabled(thirdInfo *third.ThirdInfo) bool {
	if thirdInfo == nil {
		return false
	}
	if thirdInfo.PDBThird != nil {
		return true
	}
	if thirdInfo.AdxDsp != nil && thirdInfo.AdxDsp.IsBrand() {
		return true
	}
	return thirdInfo.AdxOrder != nil && thirdInfo.AdxOrder.IsGloryPD()
}

func (a *AdV2) setDefaultAsset(asset *ad_v2.Asset, adV2Creative *ad_v2.Creative, adxOrder *adxorder.AdxOrder, platformType int64, clientVersion string, zoneID, dspID int64, system int64) {
	if adzone.AdZoneID(zoneID) == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		startTime, _ := adxOrder.GetAdSchedule()
		adV2Creative.CreateTimeText = format.GetCreateTimeText(time.Now(), startTime)
	}
	extension := adxOrder.Extension
	if extension == nil {
		return
	}
	if adV2Creative.Asset.GetDeepURL() != "" && adV2Creative.Asset.GetLandingURL() != "" {
		adV2Creative.Asset.DoubleJump = extension.DoubleJump
		if a.isCloseDoubleJump(extension.GroundControl, extension.DoubleJump, platformType) {
			adV2Creative.Asset.DoubleJump = nil
		}
		if adxOrder.GetSaleType() == adxorder.SaleTypePD && a.isQuickBackJumpPDDsp(dspID) && adV2Creative.Asset.GetDoubleJump() != Open {
			adV2Creative.Asset.QuickBackJump = thrift.BoolPtr(true)
		}
	}
	if adV2Creative.Asset.GetDeepURL() == "" && adV2Creative.Asset.GetLandingURL() != "" {
		adV2Creative.Asset.InterceptCall = extension.InterceptCall
	}
	asset.AnimateStyleConfig = extension.AnimateStyleConfig

	if system == adxdsp.SystemGlory {
		applyAnimateStyleMulti(asset, extension.AnimateStyleConfig, extension.AnimateStyleConfig2, platformType)
	}
	asset.CloseLogo = extension.CloseLogo
	if adzone.AdZoneID(zoneID) != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return
	}
	asset.LaunchHotZoneText = typeconv.ToPointer("滑动至详情页或第三方应用")
	asset.LaunchHotZoneAnimation = typeconv.ToPointer("static_button")
	if extension.LaunchHotZoneText != nil && typeconv.ToValue(extension.LaunchHotZoneText) != "" {
		asset.LaunchHotZoneText = extension.LaunchHotZoneText
	}
	if extension.LaunchHotZoneAnimation != nil && typeconv.ToValue(extension.LaunchHotZoneAnimation) != "" {
		asset.LaunchHotZoneAnimation = extension.LaunchHotZoneAnimation
	}
	asset.SwipeDistance = extension.SwipeDistance
	asset.ClickButtonStyles = extension.ClickButtonStyles
	asset.SwipeAnimation = extension.SwipeAnimation
	asset.Buttons = extension.Buttons
	asset.DropMaterial = extension.DropMaterial
	asset.DynamicEffect = extension.DynamicEffect
	asset.CreativeAssetReverse = extension.CreativeAssetReverse

	if adxOrder.GetSaleType() == adxorder.SaleTypeRTB || system == adxdsp.SystemPlutus || system == adxdsp.SystemDream {
		a.setRTBLaunchBigButton(asset, extension)
		a.setRTBLaunchFLipClickStyle(asset)
	}

	a.setFlipLevelByDspID(asset.CreativeAssetReverse, dspID)
	a.setDynamicEffectByPlatform(asset, extension.DynamicEffectConfig, platformType, clientVersion, zoneID)
	a.setUiConfig(asset, platformType, zoneID)
}

func (a *AdV2) isQuickBackJumpPDDsp(dspID int64) bool {
	if a == nil || a.QuickBackJumpPDDspWhiteList == nil || len(*a.QuickBackJumpPDDspWhiteList) == 0 {
		return false
	}
	return slices.Contains(*a.QuickBackJumpPDDspWhiteList, dspID)
}

func (a *AdV2) setRTBLaunchBigButton(asset *ad_v2.Asset, extension *adxorder.Extension) {
	if extension.GetExtensionBigButtonStyle() == Open {
		asset.BigButtonStyle = thrift.Int64Ptr(Open)
		asset.UIClickButton = &ad_v2.UIClickButton{
			Height:      thrift.Int64Ptr(82),
			Margin:      thrift.Int64Ptr(17),
			BorderWidth: thrift.Int64Ptr(6),
			FontSize:    thrift.Int64Ptr(20),
			Color:       thrift.StringPtr("#80000000"),
			BorderColor: thrift.StringPtr("#80FFFFFF"),
		}
		asset.Buttons = append(asset.Buttons, &ad_v2.ButtonInfo{BigButtonStyle: thrift.Int64Ptr(Open)})
	}
}

func (a *AdV2) setRTBLaunchFLipClickStyle(asset *ad_v2.Asset) {

	if asset.GetDynamicEffect() == DynamicEffectFlipClick {
		asset.LaunchHotZoneStyle = thrift.Int32Ptr(Open)
	}
}

func (a *AdV2) setPDBAsset(asset *ad_v2.Asset, adV2Creative *ad_v2.Creative, pdbThird *adxItem.PDBThird, zoneID, platformType int64) {
	asset.AnimateStyleConfig = pdbThird.AnimateStyleConfig
	asset.CloseLogo = pdbThird.CloseLogo
	if adV2Creative.Asset.GetDeepURL() != "" && adV2Creative.Asset.GetLandingURL() != "" {
		adV2Creative.Asset.DoubleJump = pdbThird.DoubleJump
		if a.isCloseDoubleJump(pdbThird.GroundControl, pdbThird.DoubleJump, platformType) {
			adV2Creative.Asset.DoubleJump = nil
		}
		if adV2Creative.Asset.GetDoubleJump() != Open {
			adV2Creative.Asset.QuickBackJump = pdbThird.QuickBackJump
		}
	}
	if adV2Creative.Asset.GetDeepURL() == "" && adV2Creative.Asset.GetLandingURL() != "" {
		adV2Creative.Asset.InterceptCall = pdbThird.InterceptCall
	}
	if adzone.AdZoneID(zoneID) != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return
	}
	asset.LaunchHotZoneText = pdbThird.LaunchHotZoneText
	asset.LaunchHotZoneAnimation = pdbThird.LaunchHotZoneAnimation
	asset.Shake = pdbThird.Shake
	asset.ClickButtonStyles = pdbThird.ClickButtonStyles
	asset.LaunchHotZoneStyle = pdbThird.LaunchHotZoneStyle
	asset.SwipeDistance = typeconv.ToPointer(pdbThird.SwipeDistance)
	asset.SwipeAnimation = typeconv.ToPointer(pdbThird.SwipeAnimation)
	asset.Buttons = pdbThird.Buttons
	asset.UISkipButton = pdbThird.UISkipButton
	asset.UIClickButton = pdbThird.UIClickButton
	asset.UIAdTag = pdbThird.UIAdTag
	asset.DropMaterial = pdbThird.DropMaterial
	asset.DynamicEffect = &pdbThird.DynamicEffect
	adV2Creative.CreateTimeText = format.GetCreateTimeText(time.Now(), pdbThird.StartTime)
}

func (a *AdV2) isCloseDoubleJump(groundControl *ad_v2.GroundControl, doubleJump *int32, platformType int64) bool {

	if groundControl != nil && doubleJump != nil && *doubleJump == 1 {
		djRatio := groundControl.GetIosDjRatio()
		if platformType == modelContext.PlatformTypeAndroid {
			djRatio = groundControl.GetAndroidDjRatio()
		}
		return rand.Float64() > djRatio
	}
	return false
}

func (a *AdV2) isPutTracks(prefetch bool, intelSplice *bool) bool {
	if prefetch && !(intelSplice != nil && *intelSplice) {
		return false
	}
	return true
}

func (a *AdV2) setFlipLevelByDspID(flipInfo *ad_v2.FlipInfo, dspID int64) {
	if flipInfo == nil || flipInfo.Android == nil {
		return
	}
	if flipInfo.GetAndroid().GetLevel() == adxItem.FlipLevel1st && slices.Contains([]int64{1, 21}, dspID) {
		flipLevelHighest := int64(adxItem.FlipLevelHighest)
		flipInfo.GetAndroid().Level = typeconv.ToPointer(flipLevelHighest)
	}
}

const (
	dynamicEffectFlip      = 3
	dynamicEffectFlipClick = 4
)

func (a *AdV2) setDynamicEffectByPlatform(asset *ad_v2.Asset, dynamicConfig *ad_v2.PlatformDynamicEffect, platform int64, clientVersion string, zoneID int64) {
	if dynamicConfig == nil || adzone.AdZoneID(zoneID) != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return
	}
	if platform == modelContext.PlatformTypeAndroid {
		androidConfig := dynamicConfig.GetAndroid()
		if androidConfig != nil {
			asset.DynamicEffect = androidConfig.DynamicEffect

			if androidConfig.GetDynamicEffect() == dynamicEffectFlipClick && !version.Compare(clientVersion, "10.52.0") {
				asset.DynamicEffect = typeconv.ToPointer(int32(dynamicEffectFlip))
			}
			asset.SwipeDistance = androidConfig.SwipeDistance
			asset.SwipeAnimation = androidConfig.SwipeAnimation
			asset.Buttons = androidConfig.Buttons
			asset.LaunchHotZoneText = androidConfig.LaunchHotZoneText
			asset.ClickButtonStyles = androidConfig.ClickButtonStyles
			asset.LaunchHotZoneStyle = androidConfig.LaunchHotZoneStyle
		}
		return
	}

	iOSConfig := dynamicConfig.GetIos()
	if iOSConfig != nil {
		asset.DynamicEffect = iOSConfig.DynamicEffect

		if iOSConfig.GetDynamicEffect() == dynamicEffectFlipClick && !version.Compare(clientVersion, "10.52.0") {
			asset.DynamicEffect = typeconv.ToPointer(int32(dynamicEffectFlip))
		}
		asset.SwipeDistance = iOSConfig.SwipeDistance
		asset.SwipeAnimation = iOSConfig.SwipeAnimation
		asset.Buttons = iOSConfig.Buttons
		asset.LaunchHotZoneText = iOSConfig.LaunchHotZoneText
		asset.ClickButtonStyles = iOSConfig.ClickButtonStyles
		asset.LaunchHotZoneStyle = iOSConfig.LaunchHotZoneStyle
	}
}

func (a *AdV2) setUiConfig(asset *ad_v2.Asset, platform int64, zoneID int64) {
	if adzone.AdZoneID(zoneID) != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return
	}
	var template int64 = 2
	if asset.GetImgFullScreen() {
		template = 1
	}

	if a.launchDynamicMap != nil {
		key := fmt.Sprintf("%d-%d", platform, template)
		if dynConf, ok := a.launchDynamicMap[key]; ok {
			asset.UIClickButton = dynConf.ClickButton
			asset.UISkipButton = dynConf.SkipButton
			asset.UIAdTag = dynConf.AdTag
		}
	}

	if len(asset.Buttons) > 0 && asset.Buttons[0].GetBigButtonStyle() == 1 {
		if asset.UIClickButton == nil {
			asset.UIClickButton = &ad_v2.UIClickButton{}
		}
		asset.UIClickButton.Height = typeconv.ToPointer(int64(82))
		asset.UIClickButton.Margin = typeconv.ToPointer(int64(17))
		asset.UIClickButton.BorderWidth = typeconv.ToPointer(int64(6))
		asset.UIClickButton.FontSize = typeconv.ToPointer(int64(20))
		asset.UIClickButton.Color = typeconv.ToPointer("#80000000")
		asset.UIClickButton.BorderColor = typeconv.ToPointer("#80FFFFFF")
	}
}

func (a *AdV2) constructVideoMeta(video *video_board_thrift.VideoMeta) *ad_v2.VideoInfo {
	videoInfo := &ad_v2.VideoInfo{
		Type:              typeconv.ToPointer("video"),
		URL:               video.CoverURL,
		VideoID:           typeconv.ToPointer(strconv.FormatInt(video.GetID(), 10)),
		ShowMakerEntrance: typeconv.ToPointer(false),
	}
	if video.VideoMedia != nil {
		videoInfo.Height = video.VideoMedia.Height
		videoInfo.Width = video.VideoMedia.Width
		if video.VideoMedia.Duration != nil {
			videoInfo.Duration = a.convertFloatToInt64(video.VideoMedia.Duration)
		}
	}
	if video.PlayMedia != nil {
		videoInfo.Playlist = &ad_v2.PlayList{
			Hd: a.constructVideoItem(video.PlayMedia["HD"], "hd"),
			Ld: a.constructVideoItem(video.PlayMedia["LD"], "ld"),
			Sd: a.constructVideoItem(video.PlayMedia["SD"], "sd"),
		}
	}
	return videoInfo
}

func (a *AdV2) constructVideoItem(media *video_board_thrift.PlayMedia, quality string) *ad_v2.VideoItem {
	if media == nil {
		return nil
	}
	return &ad_v2.VideoItem{
		URL:      media.PlayURL,
		Height:   media.Height,
		Width:    media.Width,
		Format:   media.Format,
		Quality:  typeconv.ToPointer(quality),
		Fps:      a.convertFloatToInt64(media.Fps),
		Duration: a.convertFloatToInt64(media.Duration),
		Bitrate:  a.convertFloatToInt64(media.Bitrate),
		Size:     media.Size,
	}
}

func (a *AdV2) convertFloatToInt64(f *float64) *int64 {
	if f != nil {
		i := int64(math.Floor(typeconv.ToValue(f)))
		return typeconv.ToPointer(i)
	}
	return nil
}

func parseLaunchDynamicUI(value string) map[string]*LaunchDynamicConfig {
	var confs []*LaunchDynamicConfig
	if err := json.Unmarshal([]byte(value), &confs); err != nil {
		log.Fatalf(context.Background(), "fail: parseLaunchDynamicUI value:%s err:%v", value, err)
		return nil
	}
	launchDynamicMap := make(map[string]*LaunchDynamicConfig)
	for _, info := range confs {
		key := fmt.Sprintf("%d-%d", info.Platform, info.Template)
		launchDynamicMap[key] = info
	}
	if len(launchDynamicMap) != 4 {
		log.Fatalf(context.Background(), "fail: LuanchDynamicMap len(%d) not equal 4", len(launchDynamicMap))
		return nil
	}
	return launchDynamicMap
}

func applyAnimateStyleMulti(asset *ad_v2.Asset, c1, c2 *ad_v2.AnimateStyleConfig, platform int64) {
	if c2 == nil {
		return
	}

	r1 := getAnimatePlatformShare(c1, platform)
	r2 := getAnimatePlatformShare(c2, platform)

	r := rand.Int31n(100)
	var selected *ad_v2.AnimateStyleConfig
	switch {
	case r < r1:
		selected = c1
	case r < r1+r2:
		selected = c2
	default:
		asset.AnimateStyleConfig = nil
		return
	}

	copied := *selected
	copied.PlatformShare = nil
	asset.AnimateStyleConfig = &copied
}

func (a *AdV2) packageNameFromDeepLink(deepURL string) string {
	if deepURL == "" || a.DeepLinkSchemePackageMap == nil {
		return ""
	}
	key := deepLinkMapKey(deepURL)
	if key == "" {
		return ""
	}
	return (*a.DeepLinkSchemePackageMap)[key]
}

func (a *AdV2) fillPackageNameFromDeepLink(asset *ad_v2.Asset, platform int64) {
	if asset == nil || platform != modelContext.PlatformTypeAndroid || asset.GetPackageName() != "" {
		return
	}
	if pkg := a.packageNameFromDeepLink(asset.GetDeepURL()); pkg != "" {
		asset.PackageName = typeconv.ToPointer(pkg)
	}
}

func getAnimatePlatformShare(cfg *ad_v2.AnimateStyleConfig, platform int64) int32 {
	if cfg == nil {
		return 0
	}
	if cfg.PlatformShare == nil || cfg.GetSwitchTag() == 0 {
		return 0
	}
	switch platform {
	case modelContext.PlatformTypeAndroid:
		return cfg.PlatformShare.GetAndroid()
	case modelContext.PlatformHarmonyApp:
		return cfg.PlatformShare.GetHarmony()
	default:
		return cfg.PlatformShare.GetIos()
	}
}

func deepLinkMapKey(rawURL string) string {
	if strings.HasPrefix(rawURL, "http://") || strings.HasPrefix(rawURL, "https://") {
		u, err := url.Parse(rawURL)
		if err != nil || u.Host == "" {
			return ""
		}
		return u.Host
	}
	idx := strings.Index(rawURL, "://")
	if idx < 0 {
		return ""
	}
	return rawURL[:idx]
}
