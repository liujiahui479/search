package launchstyle

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/apache/thrift/lib/go/thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

const (
	StyleNone      = "none"
	StyleSwipeUp   = "swipe_up"
	StyleSwipeAll  = "swipe_all"
	StyleFlip      = "flip"
	StyleShake     = "shake"
	StyleClickFlip = "reverse_click"

	DynamicEffectNone      = 0
	DynamicEffectShake     = 1
	DynamicEffectSwipe     = 2
	DynamicEffectFlip      = 3
	DynamicEffectFlipClick = 4

	MetricsPrefix = "plutus-adserver-tower.fill_launch_style.style.%d"
)

type FillLaunchStyleLogic struct {
	LaunchShakeKV       db.KV[model.LaunchShakeKey, model.LaunchShake] `inject:"launchShakeKV"`
	LaunchShakeMaxLevel *model.LaunchShakeApolloConfig
}

func (f *FillLaunchStyleLogic) Load(ctx context.Context, name string, config map[string]string) error {
	return apollo.Monitoring("application", model.LaunchShakeApolloKey, apollo.ParseAsJSON[model.LaunchShakeApolloConfig], &f.LaunchShakeMaxLevel)
}

func (f *FillLaunchStyleLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if requestCtx.GetBizContext().ZoneID != zone.AdZoneAppLaunch {
		return nil
	}

	bizCtx := requestCtx.GetBizContext()
	deviceBrand := user.GetBizUser().DeviceInfo.Brand

	for _, item := range items {
		pItem := plutusItem.GetPlutusItem(item)

		if pItem.CreativeInfo.NewAssetStruct == nil {
			continue
		}

		dynamicEffect := f.getDynamicEffect(pItem.CreativeInfo.NewAssetStruct)

		var (
			params *ad_v2.Shake
		)
		productUUID := int64(0)
		if pItem.IndexAd != nil {
			productUUID = pItem.IndexAd.GetProductUUID()
		}
		if isFlipShakeEffect(dynamicEffect) {
			params, _ = f.getLaunchShakeParams(ctx, pItem.CreativeInfo.NewAssetStruct, bizCtx.PlatformType, bizCtx.CityCode, bizCtx.ClientVersion, bizCtx.ZoneID, bizCtx.ChannelID, bizCtx.AppType, deviceBrand, productUUID)
		}

		if dynamicEffect == modelContext.DynamicEffectShake && params != nil {
			params.Type = thrift.Int32Ptr(modelContext.DynamicEffectShake)
		}

		pItem.Shake = params
		pItem.DynamicEffect = dynamicEffect

		if pItem.DynamicEffect == modelContext.DynamicEffectFlipClick {
			pItem.LaunchHotZoneStyle = thrift.Int32Ptr(1)
		}

		if pItem.CreativeInfo.NewAssetStruct.GetBigButtonStyle() == 1 {
			pItem.LaunchButtonStyle = f.getLaunchBigButtonStyle()
			pItem.LaunchButtons = append(pItem.LaunchButtons, &ad_v2.ButtonInfo{BigButtonStyle: thrift.Int64Ptr(1)})
		}

		statsd.Increment(fmt.Sprintf(MetricsPrefix, dynamicEffect))

	}

	return nil
}

func (f *FillLaunchStyleLogic) getLaunchShakeParams(ctx context.Context, asset *ad_v2.Asset, platform, cityCode int64, appVersion string, zoneID, channelID int64, appType int, deviceBrand string, productUUID int64) (*ad_v2.Shake, bool) {
	if f.LaunchShakeKV == nil || asset == nil {
		return nil, false
	}

	shake, err := f.LaunchShakeKV.Get(ctx, model.LaunchShakeKey{
		Platform:    platform,
		CityCode:    cityCode,
		AppVersion:  appVersion,
		ShakeLevel:  f.LaunchShakeMaxLevel.MaxLevelForPlatform(platform),
		UsePersonal: f.LaunchShakeMaxLevel.UseAdxPersonal,
		IsShake:     f.getDynamicEffect(asset) == modelContext.DynamicEffectShake,
		ZoneID:      zoneID,
		ChannelID:   channelID,
		AppType:     appType,
		DeviceBrand: deviceBrand,
		ProductUUID: productUUID,
	})
	if err != nil {
		log.Errorf(ctx, "[launchstyle] get launch shake failed platform=%d city_code=%d app_version=%s zone_id=%d channel_id=%d app_type=%d product_uuid=%d err=%v",
			platform, cityCode, appVersion, zoneID, channelID, appType, productUUID, err)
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

func shakeLevelFromAsset(asset *ad_v2.Asset, platform int64) int64 {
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

func isFlipShakeEffect(dynamicEffect int32) bool {
	return dynamicEffect == modelContext.DynamicEffectShake ||
		dynamicEffect == modelContext.DynamicEffectFlip ||
		dynamicEffect == modelContext.DynamicEffectFlipClick
}

func (f *FillLaunchStyleLogic) getStyleType(asset *ad_v2.Asset) string {
	if len(asset.ClickButtonStyles) == 0 {
		return StyleNone
	}
	return asset.ClickButtonStyles[0]
}

func (f *FillLaunchStyleLogic) getDynamicEffect(asset *ad_v2.Asset) int32 {
	if asset == nil {
		return DynamicEffectNone
	}
	dynamicEffect := f.getShakeParams(f.getStyleType(asset))
	if dynamicEffect != DynamicEffectNone {
		return dynamicEffect
	}

	switch asset.GetDynamicEffect() {
	case DynamicEffectShake, DynamicEffectSwipe, DynamicEffectFlip, DynamicEffectFlipClick:
		return asset.GetDynamicEffect()
	default:
		return DynamicEffectNone
	}
}

func (f *FillLaunchStyleLogic) getShakeParams(styleType string) (dynamicEffect int32) {

	switch styleType {
	case StyleShake:
		dynamicEffect = int32(modelContext.DynamicEffectShake)
	case StyleFlip:
		dynamicEffect = int32(modelContext.DynamicEffectFlip)
	case StyleClickFlip:
		dynamicEffect = int32(modelContext.DynamicEffectFlipClick)
	}
	return
}

func (f *FillLaunchStyleLogic) getLaunchBigButtonStyle() *ad_v2.UIClickButton {

	buttonStyle := &ad_v2.UIClickButton{
		Height:      thrift.Int64Ptr(82),
		Margin:      thrift.Int64Ptr(17),
		BorderWidth: thrift.Int64Ptr(6),
		FontSize:    thrift.Int64Ptr(20),
		Color:       thrift.StringPtr("#80000000"),
		BorderColor: thrift.StringPtr("#80FFFFFF"),
	}
	return buttonStyle
}
