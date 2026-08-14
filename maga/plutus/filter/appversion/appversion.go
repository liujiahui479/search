package appversion

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

type APPVersionFilter struct {
	*filter.TelemetryFilter
	appVersion *AppVersion
}

func (av *APPVersionFilter) InitLogic(name string, config map[string]string) (any, error) {
	av.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	av.appVersion = NewAppVersion()
	av.TelemetryFilterFunc = av.Filter
	return av, nil
}

type appVersionParam struct {
	appClientVersion string
	zoneID           int64
	platform         int64
	versionMap       map[string]bool
	appFlavor        string
	homePageType     string
}

func (av *APPVersionFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	appClientVersion := requestCtx.GetBizContext().ClientVersion

	if appClientVersion == "" {
		return items, nil
	}

	versionMap := av.versionMap(requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().PlatformType, appClientVersion)
	param := &appVersionParam{
		appClientVersion: appClientVersion,
		zoneID:           requestCtx.GetBizContext().ZoneID,
		platform:         requestCtx.GetBizContext().PlatformType,
		versionMap:       versionMap,
		appFlavor:        requestCtx.GetBizContext().Headers["x-app-flavor"],
		homePageType:     plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType,
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if reason, ok := av.check(ctx, item, param); ok {
			results = append(results, item)
		} else {
			statsd.Increment(fmt.Sprintf("plutus.filter.appversion.reason.%s.count", reason))
		}
	}
	return results, nil
}

func (av *APPVersionFilter) check(ctx context.Context, item *model.FrameItem, param *appVersionParam) (string, bool) {
	indexAd := plutusModel.GetIndexAd(ctx, item)
	if show, ok := param.versionMap[indexAd.GetTargetType()]; ok && !show {
		return "version", false
	}

	if !av.checkGooglePlay(param.platform, param.appFlavor, param.appClientVersion, indexAd.GetTargetType()) {
		return "checkGooglePlay", false
	}

	template := plutusModel.GetIndexCreative(ctx, item).GetTemplateName()
	if !av.checkPlayClick(param.zoneID, plutusModel.GetBidType(ctx, item), param.appClientVersion, template) {
		return "checkPlayClick", false
	}

	if !av.checkCreativeTemplate(param.versionMap, template) {
		return "checkCreativeTemplate", false
	}
	return "", true
}

func (av *APPVersionFilter) versionMap(adZoneID, platform int64, clientVersion string) map[string]bool {
	versions := av.appVersion.Version(adZoneID, platform)
	versionMap := make(map[string]bool, len(versions))
	for template, v := range versions {
		if v == "" || clientVersion == "" {
			continue
		}
		versionMap[template] = version.Compare(clientVersion, v)
	}
	return versionMap
}

func (av *APPVersionFilter) checkGooglePlay(platform int64, appFlavor, clientVersion, targetType string) bool {
	if platform != modelContext.PlatformTypeAndroid || appFlavor != AppFlavorGooglePlay || targetType != creativedb.TargetTypeAndroid {
		return true
	}
	return !version.Compare(clientVersion, VersionGooglePlay)
}

func (av *APPVersionFilter) checkPlayClick(zoneID, bidType int64, clientVersion, template string) bool {
	return !plutusModel.IsVideoCPMAd(bidType, template) || (zoneID == modelZone.AdZoneAppAnswerNewBig || zoneID == modelZone.AdZoneArticleBottom) ||
		version.Compare(clientVersion, VersionPlayClickVersion)
}

func (av *APPVersionFilter) checkCreativeTemplate(versionMap map[string]bool, templateName string) bool {
	show, ok := versionMap[templateName]
	if !ok || show {
		return true
	}
	return false
}
