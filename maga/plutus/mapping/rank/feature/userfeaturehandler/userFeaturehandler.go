package userfeaturehandler

import (
	"context"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/effectuserdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/packagelabeldb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	feature_user "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

const (
	defaultTimeStamp int64 = -1

	windowSecD1  = int64(86400)
	windowSecD3  = int64(86400 * 3)
	windowSecD7  = int64(86400 * 7)
	windowSecD30 = int64(86400 * 30)
)

type UserFeatureHandler struct {
	packageLabelKV        *packagelabeldb.PackageLabelKV
	packageRatioMappingKV *packagelabeldb.PackageRatioMappingKV
	UserFeatureKV         db.KV[int64, *feature.UserInfo]
	UserEffectRollingKV   db.KV[int64, *effectuserdb.UserEffectRollingStats]
}

func NewUserFeatureHandler(
	labelKV *packagelabeldb.PackageLabelKV,
	ratioMappingKV *packagelabeldb.PackageRatioMappingKV,
	userEffectRollingKV db.KV[int64, *effectuserdb.UserEffectRollingStats],
	userFeatureKV db.KV[int64, *feature.UserInfo],
) *UserFeatureHandler {
	return &UserFeatureHandler{
		packageLabelKV:        labelKV,
		packageRatioMappingKV: ratioMappingKV,
		UserEffectRollingKV:   userEffectRollingKV,
		UserFeatureKV:         userFeatureKV,
	}
}

func (h *UserFeatureHandler) GenerateUserFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *feature.UserInfo {
	bizCtx := requestCtx.GetBizContext()
	pandoraCtx := plutusContext.PlutusContext(bizCtx.Pandora)
	bizUser := user.GetBizUser()
	pandoraUser := plutusUser.PlutusUser(bizUser.Pandora)
	now := bizCtx.Timestamp.Unix()

	effectUserID := h.getEffectUserID(ctx, requestCtx, user)

	if effectUserID == 0 {
		return &feature.UserInfo{EffectLeagueUser: &feature_user.EffectLeagueUser{}}
	}

	leagueUserFeature := &feature_user.EffectLeagueUser{}

	deviceType, deviceId := h.getDeviceInfo(bizUser.DeviceInfo, bizCtx.UserAgent)
	leagueUserFeature.Oaid = strings.ToUpper(bizUser.DeviceInfo.OAID)
	leagueUserFeature.Imei = strings.ToUpper(bizUser.DeviceInfo.IMEI)
	leagueUserFeature.Idfa = strings.ToUpper(bizUser.DeviceInfo.IDFA)
	leagueUserFeature.IdfaMd5 = strings.ToUpper(bizUser.DeviceInfo.IDFAMd5)
	leagueUserFeature.OaidMd5 = strings.ToUpper(bizUser.DeviceInfo.OAIDMd5)
	leagueUserFeature.Brand = strings.ToUpper(bizUser.DeviceInfo.Brand)
	leagueUserFeature.Model = strings.ToUpper(bizUser.DeviceInfo.Model)
	leagueUserFeature.UserAgent = strings.ToUpper(bizCtx.UserAgent)
	leagueUserFeature.AppList = bizUser.InstalledAPPList
	leagueUserFeature.CrowTagList = pandoraCtx.ZMCrowdPackageIDs
	leagueUserFeature.OneId = pandoraUser.OneID
	leagueUserFeature.MemberId = plutusModel.GetMemberID(ctx, user)
	leagueUserFeature.DeviceType = deviceType
	leagueUserFeature.DeviceId = strings.ToUpper(deviceId)

	if len(bizUser.DeviceInfo.CAIDs) > 0 {
		leagueUserFeature.Caid1 = strings.ToUpper(bizUser.DeviceInfo.CAIDs[0].String())
	}
	if len(bizUser.DeviceInfo.CAIDs) > 1 {
		leagueUserFeature.Caid2 = strings.ToUpper(bizUser.DeviceInfo.CAIDs[1].String())
	}

	userFeature, err := h.UserFeatureKV.Get(ctx, effectUserID)
	if err != nil {
		log.Warnf(ctx, "GenerateUserFeature get userFeature failed: %v", err)
	}

	lastNFeature := h.getLastNFeature(ctx, requestCtx, user, userFeature)
	if lastNFeature != nil {
		leagueUserFeature.LastNByCreative = lastNFeature.LastNByCreative
		leagueUserFeature.LastNByAdvertiser = lastNFeature.LastNByAdvertiser
		leagueUserFeature.LastNByBundle = lastNFeature.LastNByBundle

		leagueUserFeature.LastViewTimeStamp = lastNFeature.LastViewTimeStamp
		leagueUserFeature.LastClickTimeStamp = lastNFeature.LastClickTimeStamp
		leagueUserFeature.LastArouseTimeStamp = lastNFeature.LastArouseTimeStamp
		leagueUserFeature.LastConversionTimeStamp = lastNFeature.LastConversionTimeStamp

		leagueUserFeature.TotalRequest = lastNFeature.TotalRequest
		leagueUserFeature.RequestBundleCount = lastNFeature.RequestBundleCount
		leagueUserFeature.TotalDelivery = lastNFeature.TotalDelivery
		leagueUserFeature.DeliveryBundleCount = lastNFeature.DeliveryBundleCount
		leagueUserFeature.TotalActualDelivery = lastNFeature.TotalActualDelivery
		leagueUserFeature.ActualDeliveryBundleCount = lastNFeature.ActualDeliveryBundleCount
		leagueUserFeature.RequestBundles = lastNFeature.RequestBundles
		leagueUserFeature.DeliveryBundles = lastNFeature.DeliveryBundles
		leagueUserFeature.ActualDeliveryBundles = lastNFeature.ActualDeliveryBundles
	}

	leagueUserFeature.OfflineBundleRatio = h.buildBundleRatio(pandoraCtx.PackageRatio)
	bundleNames, bundleFirstLevelLabels := h.buildBundleList(pandoraCtx.PackageTags)
	leagueUserFeature.OfflineBundleNames = bundleNames
	leagueUserFeature.OfflineBundleFirstLevelLabels = bundleFirstLevelLabels
	bundle7dNames, bundle7dFirstLevelLabels := h.buildBundleList(pandoraCtx.Package7dTags)
	leagueUserFeature.Offline_7DBundleNames = bundle7dNames
	leagueUserFeature.OfflineBundle_7DFirstLevelLabels = bundle7dFirstLevelLabels

	leagueUserFeature.Gender = cast.ToString(int64(bizUser.Gender))
	leagueUserFeature.Language = bizUser.DeviceInfo.Language

	leagueUserFeature.OppoGender = pandoraCtx.OppoGender
	leagueUserFeature.OppoAgeBucket = pandoraCtx.OppoAgeBucket
	leagueUserFeature.RtaFirstIndustry = pandoraCtx.FirstIndustryTags
	leagueUserFeature.RtaSecondIndustry = pandoraCtx.SecondIndustryTags

	leagueUserFeature.RealtimeStatsExclQuickapp = h.buildRealtimeStatsExclQuickapp(userFeature.GetEffectLeaguePaidCvrUser())

	leagueUserFeature.SequenceExclQuickapp = h.buildSequenceExclQuickapp(userFeature.GetEffectLeaguePaidCvrUser(), now)

	leagueUserFeature.AttributionStatsExclQuickapp = h.buildAttributionStatsExclQuickapp(userFeature.GetEffectLeaguePaidCvrUser(), now)

	leagueUserFeature.OfflineStatsExclQuickapp = h.buildOfflineStatsExclQuickapp(ctx, effectUserID)

	return &feature.UserInfo{
		EffectLeagueUser: leagueUserFeature,
	}
}

func (h *UserFeatureHandler) getEffectUserID(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) int64 {
	bizCtx := requestCtx.GetBizContext()
	pandoraUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)
	if bizCtx.ZoneID == zone.AdZoneZhiMengFeed {
		return pandoraUser.OneID
	}
	return plutusModel.GetMemberID(ctx, user)
}

func (h *UserFeatureHandler) getDeviceInfo(deviceInfo *modelUser.DeviceInfo, userAgent string) (typ string, id string) {
	if len(deviceInfo.CAIDs) > 0 {
		if len(deviceInfo.CAIDs) > 1 {
			return "caid2", deviceInfo.CAIDs[1].String()
		}
		return "caid1", deviceInfo.CAIDs[0].String()
	}
	if deviceInfo.IDFA != "" {
		return "idfa", deviceInfo.IDFA
	}
	if deviceInfo.IDFAMd5 != "" {
		return "idfa_md5", deviceInfo.IDFAMd5
	}
	if deviceInfo.OAID != "" {
		return "oaid", deviceInfo.OAID
	}
	if deviceInfo.OAIDMd5 != "" {
		return "oaid_md5", deviceInfo.OAIDMd5
	}
	if deviceInfo.IMEI != "" {
		return "imei", deviceInfo.IMEI
	}
	if userAgent != "" {
		return "user_agent", userAgent
	}
	return "", ""
}

func derefBehaviorScan(p *plutusUser.BehaviorScan) plutusUser.BehaviorScan {
	if p == nil {
		return plutusUser.BehaviorScan{}
	}
	return *p
}

func (h *UserFeatureHandler) buildBundleList(pIDs []string) (bundleNames, firstLevelLabels []string) {
	if h.packageLabelKV == nil || len(pIDs) == 0 {
		return nil, nil
	}
	bundleNames = make([]string, 0, len(pIDs))
	firstLevelLabels = make([]string, 0, len(pIDs))
	for _, pID := range pIDs {
		label := h.packageLabelKV.Get(pID)
		if label == nil {
			continue
		}
		bundleNames = append(bundleNames, label.PackageName)
		firstLevelLabels = append(firstLevelLabels, label.FirstLevelLabel)
	}
	return
}

func (h *UserFeatureHandler) buildBundleRatio(ratios []float64) map[string]float64 {
	if h.packageRatioMappingKV == nil || len(ratios) == 0 {
		return nil
	}
	result := make(map[string]float64, len(ratios))
	for i, v := range ratios {
		if label := h.packageRatioMappingKV.Get(i); label != "" {
			result[label] = v
		}
	}
	return result
}
