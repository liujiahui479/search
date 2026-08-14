package launch

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"git.in.zhihu.com/thrift-go/ad_ray_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/fill/launch/cvfilter"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/fill/launch/raycache"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

type launchParam struct {
	timeStamp        int64
	zoneID           int64
	isLaunchRealtime bool
	clientVersion    *string
	platform         int64
	cityCode         int64
	channelID        int64
	deviceBrand      string
	ip               string
}

// @TYPE: user
type FillLaunch struct {
	*model.FrameMappingLogic

	AdRayService        ad_ray_thrift.AdRayService                     `inject:"rpc_service"`
	LaunchShakeKV       db.KV[model.LaunchShakeKey, model.LaunchShake] `inject:"launchShakeKV"`
	BrandLaunchShakeKV  db.KV[model.LaunchShakeKey, model.LaunchShake] `inject:"brandLaunchShakeKV"`
	LaunchShakeMaxLevel *model.LaunchShakeApolloConfig
	adRayCache          *raycache.RayCache

	plutusAgentIDs map[int64]struct{}
	unknowCityCode map[int64]bool
}

func (b *FillLaunch) InitLogic(name string, config map[string]string) (any, error) {
	b.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	b.MappingFunc = b.FillLaunch

	var err error
	b.adRayCache, err = raycache.NewRayCache(b.AdRayService)
	b.plutusAgentIDs = map[int64]struct{}{
		12: {}, 19: {}, 8533: {}, 7514: {}, 544: {}, 21920: {}, 513476: {}, 542405: {},
	}
	b.unknowCityCode = map[int64]bool{
		0:      true,
		100000: true,
		990000: true,
	}
	if err != nil {
		return b, err
	}
	if err := apollo.Monitoring("application", model.LaunchShakeApolloKey, apollo.ParseAsJSON[model.LaunchShakeApolloConfig], &b.LaunchShakeMaxLevel); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *FillLaunch) FillLaunch(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	modeCtx := requestCtx.GetBizContext()
	if len(items) == 0 {
		return nil
	}
	param := &launchParam{
		timeStamp:        modeCtx.Timestamp.Unix(),
		zoneID:           modeCtx.ZoneID,
		platform:         modeCtx.PlatformType,
		cityCode:         modeCtx.CityCode,
		channelID:        modeCtx.ChannelID,
		ip:               modeCtx.UserIP,
		clientVersion:    typeconv.ToPointer(modeCtx.ClientVersion),
		isLaunchRealtime: adxModel.IsLaunchRealtime(modeCtx.ZoneID, modeCtx.Prefetch),
		deviceBrand:      user.GetBizUser().DeviceInfo.Brand,
	}
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		adxIt = b.fillLaunch(adxIt, param, requestCtx.GetBizContext().AppType)
		item.GetBizItem().Pandora = adxIt
	}
	return nil
}

func (b *FillLaunch) fillLaunch(item *adxItem.Item, param *launchParam, appType int) *adxItem.Item {
	var launchHotZoneText *string = nil
	var launchHotZoneSkipPosition *int64 = nil
	rectifyOldVersion := version.Compare(typeconv.ToValue(param.clientVersion), "7.8.0")
	if rectifyOldVersion {
		launchHotZoneText = typeconv.ToPointer(hotZoneText)
		launchHotZoneSkipPosition = typeconv.ToPointer(int64(skipPosition))
	}

	filteredAdsV2 := make([]*ad_v2.AdV2, 0, len(item.NewAd.AdsV2))
	for _, adV2 := range item.NewAd.AdsV2 {
		adV2.Creatives = b.fillPluginType(adV2.Creatives)
		if b.shouldDropLaunchAdByClientVersion(adV2, param) {
			continue
		}
		if adV2.Expand == nil {
			adV2.Expand = &ad_v2.Expand{}
		}
		adV2.Expand.LaunchTimeout = typeconv.ToPointer(int64(launchTimeoutIncr))
		b.fillLaunchRealtime(item, adV2, param)
		b.fillLaunchButton(adV2, item, param, rectifyOldVersion, launchHotZoneText, launchHotZoneSkipPosition, appType)
		filteredAdsV2 = append(filteredAdsV2, adV2)
	}
	item.NewAd.AdsV2 = filteredAdsV2
	return item
}

func (b *FillLaunch) fillLaunchRealtime(adxIt *adxItem.Item, adV2 *ad_v2.AdV2, param *launchParam) {
	if !param.isLaunchRealtime {
		return
	}
	if adV2.Prefetch != nil {
		adV2.Prefetch.ViewInterval = b.adRayCache.GetWarmStartSecond(param.timeStamp)
	}

	var imgPlayDuration int64 = launchImgPlayDuration
	if adxIt.PartyID == adxItem.PartyIDPlutus {
		_, ok := b.plutusAgentIDs[adxIt.AgentID]
		if ok {
			imgPlayDuration = launchImgPlutusDuration
		}
	}
	for _, c := range adV2.Creatives {
		if c.Asset == nil {
			continue
		}
		c.Asset.ImgPlayDuration = typeconv.ToPointer(imgPlayDuration)
		c.Asset.ImgDeeplink = typeconv.ToPointer(int64(launchImgDeepLink))
	}
}

func (b *FillLaunch) shouldDropLaunchAdByClientVersion(adV2 *ad_v2.AdV2, param *launchParam) bool {
	if adV2 == nil || param == nil || adzone.AdZoneID(param.zoneID) != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return false
	}

	disableInteractiveStyle, _ := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer(disableLaunchStyleVersion))
	if disableInteractiveStyle == -1 {
		return false
	}

	for _, creative := range adV2.Creatives {
		if creative == nil || creative.Asset == nil {
			continue
		}
		if creative.Asset.GetSwipeAnimation() == "ball_multiway" {
			return true
		}
	}

	return false
}

func rewriteSwipeAllByClientVersion(asset *ad_v2.Asset, param *launchParam) {
	if asset == nil || param == nil {
		return
	}

	supportSwipeAll, _ := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("8.32.0"))
	if supportSwipeAll >= 0 {
		return
	}

	clickButtonStyles := make([]string, 0, len(asset.ClickButtonStyles))
	for _, style := range asset.ClickButtonStyles {
		if style == swipeAll {
			style = swipeUp
		}
		clickButtonStyles = append(clickButtonStyles, style)
	}
	asset.ClickButtonStyles = clickButtonStyles
}

func (b *FillLaunch) fillPluginType(creatives []*ad_v2.Creative) []*ad_v2.Creative {
	for _, c := range creatives {

		if c.Asset != nil && c.Asset.NativeAsset != nil && c.Asset.NativeAsset.PluginType == nil {
			c.Asset.NativeAsset.PluginType = typeconv.ToPointer("")
		}
	}
	return creatives
}

func isFlipShakeEffect(dynamicEffect int32) bool {
	return dynamicEffect == dynamicEffectShake ||
		dynamicEffect == dynamicEffectFlip ||
		dynamicEffect == dynamicEffectFlipClick
}

func (b *FillLaunch) fillLaunchButton(adV2 *ad_v2.AdV2, item *adxItem.Item, param *launchParam, rectifyOldVersion bool, launchHotZoneText *string, launchHotZoneSkipPosition *int64, appType int) {
	if adzone.AdZoneID(param.zoneID) != adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return
	}

	adV2.IterateStrategy = []string{"F1"}

	var innerDomain bool
	if len(adV2.Creatives) > 0 {
		innerDomain = adV2.Creatives[0].GetInnerDomain()
	}

	if param.platform == modelContext.PlatformTypeAndroid && adV2.PlayClick == nil {
		adV2.PlayClick = typeconv.ToPointer(int64(-1))
	}
	adV2.Expand.LaunchClickZone = b.genLaunchClickZone(innerDomain, rectifyOldVersion, param)
	adV2.Expand.LaunchHotZoneText = launchHotZoneText
	for _, c := range adV2.Creatives {
		if c.Asset == nil {
			c.Asset = ad_v2.NewAsset()
		}

		for _, button := range c.Asset.Buttons {
			if button != nil {
				button.Height = typeconv.ToPointer(int64(buttonHeight))
				button.Margin = typeconv.ToPointer(int64(buttonMargin))
			}
		}

		if c.Asset.SwipeDistance != nil {
			c.Asset.SwipeDistance = typeconv.ToPointer(int32(swipeDistance))
		}

		supportSwipeAll, _ := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("8.32.0"))
		if c.Asset.GetSwipeAnimation() != "ball_multiway" || supportSwipeAll == -1 {
			clickButtonStyles := make([]string, 0, len(c.Asset.ClickButtonStyles))
			for _, style := range c.Asset.ClickButtonStyles {
				if style == swipeAll {
					style = swipeUp
				}
				clickButtonStyles = append(clickButtonStyles, style)
			}
			c.Asset.ClickButtonStyles = clickButtonStyles
		}
		if c.Asset.Shake == nil {
			if isFlipShakeEffect(c.Asset.GetDynamicEffect()) {
				if shake, ok := b.getLaunchShake(c.Asset, item, param, appType); ok {
					c.Asset.Shake = shake
				}
			}
		}
		if c.Asset.GetDynamicEffect() == dynamicEffectShake && c.Asset.Shake != nil {
			c.Asset.Shake.Type = typeconv.ToPointer(int32(dynamicEffectShake))
		}

		if c.Asset.GetLaunchHotZoneText() == "" {
			c.Asset.LaunchHotZoneText = launchHotZoneText
		}
		if c.Asset.LaunchHotZoneSkipPosition == nil {
			c.Asset.LaunchHotZoneSkipPosition = launchHotZoneSkipPosition
		}

		if !rectifyOldVersion {
			c.Asset.LaunchHotZoneSkipPosition = nil
		}
		vmin, _ := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("7.19.0"))
		vmax, _ := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("7.21.0"))

		if (vmin == 1 || vmin == 0) && (vmax == -1 || vmax == 0) && (param.platform == modelContext.PlatformTypeAndroid) && (c.Asset.LaunchHotZoneAnimation == nil) {
			c.Asset.LaunchHotZoneAnimation = typeconv.ToPointer(hotZoneAnimationStyle)
		}
		if c.VideoInfo != nil && c.VideoInfo.VideoID != nil {
			v1, err1 := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("7.19.0"))
			v2, err2 := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("7.19.1"))
			if (param.platform == modelContext.PlatformTypeIOS && err1 == nil && v1 == 0) ||
				(param.platform == modelContext.PlatformTypeIOS && err2 == nil && v2 == 0) {
				c.Asset.LaunchHotZoneSkipPosition = typeconv.ToPointer(int64(hotZoneSkipPositionSeparate))
			}
		}
		if param.platform == modelContext.PlatformTypeAndroid {
			v1, err1 := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("7.11.0"))
			v2, err2 := cvfilter.CompareVersionNew(param.clientVersion, typeconv.ToPointer("7.24.0"))
			if (err1 == nil && v1 >= 0) && (err2 == nil && v2 < 0) {
				c.Asset.LaunchHotZoneSkipPosition = typeconv.ToPointer(int64(hotZoneSkipPositionSeparate))
				c.Asset.LaunchHotZoneAnimation = typeconv.ToPointer(hotZoneAnimationStyle)
			}
		}

	}
	return
}

func (b *FillLaunch) getLaunchShake(asset *ad_v2.Asset, item *adxItem.Item, param *launchParam, appType int) (*ad_v2.Shake, bool) {
	if asset == nil || param == nil {
		return nil, false
	}
	var kv db.KV[model.LaunchShakeKey, model.LaunchShake]
	var shakeLevel int64
	var usePersonal bool
	bizLine := launchBizLine(item)
	if bizLine == model.LaunchShakeBizLineBrand {
		kv = b.BrandLaunchShakeKV
		maxLevel := b.LaunchShakeMaxLevel.MaxLevelForPlatform(param.platform)
		shakeLevel = launchShakeLevelFromAsset(asset, param.platform)
		if shakeLevel == 0 || shakeLevel > maxLevel {
			shakeLevel = maxLevel
		}
		usePersonal = b.LaunchShakeMaxLevel.UseRayPersonal
	} else {
		kv = b.LaunchShakeKV
		shakeLevel = b.LaunchShakeMaxLevel.MaxLevelForPlatform(param.platform)
		usePersonal = b.LaunchShakeMaxLevel.UseAdxPersonal
	}

	key := model.LaunchShakeKey{
		Platform:    param.platform,
		CityCode:    param.cityCode,
		AppVersion:  typeconv.ToValue(param.clientVersion),
		ShakeLevel:  shakeLevel,
		UsePersonal: usePersonal,
		IsShake:     asset.GetDynamicEffect() == dynamicEffectShake,
		ZoneID:      param.zoneID,
		ChannelID:   param.channelID,
		AppType:     appType,
		DeviceBrand: param.deviceBrand,
	}
	if item != nil && item.AdxOrder != nil {
		key.DspID = item.AdxOrder.DspID
		if item.AdxOrder.Extension != nil {
			key.GloryAdID = item.AdxOrder.Extension.GetExtensionAdID()
		}
	}
	shake, err := kv.Get(context.Background(), key)
	if err != nil {
		log.Errorf(context.Background(), "[launch] get launch shake failed key=%+v err=%v", key, err)
		return launchShakeToAdV2(model.NewDefaultLaunchShake()), true
	}
	return launchShakeToAdV2(shake), true
}

func launchShakeToAdV2(s model.LaunchShake) *ad_v2.Shake {
	return &ad_v2.Shake{
		Type:           s.Type,
		Content:        s.Content,
		Slope:          s.Slope,
		Acceleration:   s.Acceleration,
		SlopeRoll:      s.SlopeRoll,
		SlopePitch:     s.SlopePitch,
		ShakeLimit:     s.ShakeLimit,
		SlopeRollPair:  s.SlopeRollPair,
		SlopePitchPair: s.SlopePitchPair,
		SlopePair:      s.SlopePair,
	}
}

func launchBizLine(item *adxItem.Item) model.LaunchShakeBizLine {
	if item == nil {
		return model.LaunchShakeBizLineProgrammatic
	}
	if item.IsGloryPDB() || (item.AdxOrder != nil && item.AdxOrder.IsGloryPD()) {
		return model.LaunchShakeBizLineBrand
	}
	return model.LaunchShakeBizLineProgrammatic
}

func launchShakeLevelFromAsset(asset *ad_v2.Asset, platform int64) int64 {
	if asset == nil {
		return 0
	}
	flipInfo := asset.GetCreativeAssetReverse()
	if flipInfo == nil {
		return 0
	}
	var angle *ad_v2.Angle
	if platform == modelContext.PlatformTypeIOS {
		angle = flipInfo.GetIos()
	} else {
		angle = flipInfo.GetAndroid()
	}
	if angle == nil {
		return 0
	}
	return angle.GetLevel()
}

func (b *FillLaunch) genLaunchClickZone(innerDomain, rectifyOldVersion bool, param *launchParam) *int64 {
	launchClickZone := int64(hotZoneClickType)
	if !rectifyOldVersion {
		return typeconv.ToPointer(launchClickZone)
	}

	if _, ok := b.unknowCityCode[param.cityCode]; ok {
		return typeconv.ToPointer(launchClickZone)
	}
	for _, strategy := range b.adRayCache.GetHotAreaStrategy() {
		if ok := b.judgeBuildDate(strategy.StrategyType, strategy.BuiltDate); !ok {
			continue
		}
		if ok := b.judgeClientVersion(param.platform, param.clientVersion, strategy.CompareVersion); !ok {
			continue
		}
		if ok := b.judgeURLType(innerDomain, strategy.URLType); !ok {
			continue
		}

		if ok := b.judgeBuiltIP(param.ip, strategy.BuiltIPMaps); ok {
			launchClickZone = int64(hotZoneFullClickType)
			break
		} else if ok := b.judgeBlackCity(param.cityCode, strategy.BlackListCityMaps); ok {
			launchClickZone = int64(hotZoneFullClickType)
			break
		}
	}
	return typeconv.ToPointer(launchClickZone)
}
