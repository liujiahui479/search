package response

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	templateSpecificationAndroid   = "5.37"
	templateSpecificationIOS       = "4.35"
	tempLaunchSpecificationAndroid = "6.1"
	tempLaunchSpecificationIOS     = "6.1"
	tempFrontEndAdJSONAndroid      = "5.44"
	tempFrontEndAdJSONIOS          = "4.42"
	appAdjsonOnlyAndroid           = "6.8"
	appAdjsonOnlyIOS               = "6.8"
)

func (f *FillResponseLogic) constructAdJSON(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	newStyle *string,
) bool {

	if !f.adJSONVersion(requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().PlatformType, requestCtx.GetBizContext().ClientVersion) {
		log.Errorf(ctx, "ad json zoneID:%d platform: %d version: %s error", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().PlatformType, requestCtx.GetBizContext().ClientVersion)
		statsd.Increment(fmt.Sprintf(adjsonBucket, requestCtx.GetBizContext().ZoneID, "version"))
		return false
	}

	if !f.adJSONStyle(requestCtx.GetBizContext().ZoneID, newStyle, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).XAdStyles) {
		log.Errorf(ctx, "ad json style error,zone: %d", requestCtx.GetBizContext().ZoneID)
		statsd.Increment(fmt.Sprintf(adjsonBucket, requestCtx.GetBizContext().ZoneID, "style"))
		return false
	}

	if !f.adJSONTemplate(plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_()) {
		log.Errorf(ctx, "ad json template: %s error", plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_())
		statsd.Increment(fmt.Sprintf(adjsonBucket, requestCtx.GetBizContext().ZoneID, "template"))
		return false
	}

	if !f.adJSONNewAsset(plutusModel.GetCreativeInfo(ctx, item).NewAsset) {
		log.Errorf(ctx, "ad json new asset: %s error", plutusModel.GetCreativeInfo(ctx, item).NewAsset)
		statsd.Increment(fmt.Sprintf(adjsonBucket, requestCtx.GetBizContext().ZoneID, "asset"))
		return false
	}

	return true
}

func (f *FillResponseLogic) adJSONVersion(zoneID int64, platform int64, clientVersion string) bool {
	if zone.IsNoneVersionCanAdJSONZoneIDs(zoneID) {
		return true
	}
	if zoneID == modelZone.AdZoneAppLaunch {
		return f.adJSONLaunchZoneVersion(platform, clientVersion)
	}
	if zone.IsAppFrontEndZone(zoneID) {
		return f.adJSONFrontEndVersion(platform, clientVersion)
	}
	return f.adJSONAppNormalZoneVersion(zoneID, platform, clientVersion)
}

func (f *FillResponseLogic) adJSONLaunchZoneVersion(platform int64, clientVersion string) bool {
	if platform == modelContext.PlatformTypeAndroid {
		return version.Compare(clientVersion, tempLaunchSpecificationAndroid)
	} else if platform == modelContext.PlatformTypeIOS {
		return version.Compare(clientVersion, tempLaunchSpecificationIOS)
	} else if platform == modelContext.PlatformHarmonyApp {
		return true
	}
	return false
}

func (f *FillResponseLogic) adJSONFrontEndVersion(platform int64, clientVersion string) bool {
	if platform == modelContext.PlatformTypeAndroid {
		return version.Compare(clientVersion, tempFrontEndAdJSONAndroid)
	} else if platform == modelContext.PlatformTypeIOS {
		return version.Compare(clientVersion, tempFrontEndAdJSONIOS)
	} else if platform == modelContext.PlatformHarmonyApp {
		return true
	}
	return false
}

func (f *FillResponseLogic) adJSONAppNormalZoneVersion(zoneID int64, platform int64, clientVersion string) bool {
	if !zone.IsAppStyleZone(zoneID) {
		return true
	}
	if platform == modelContext.PlatformTypeAndroid {
		return version.Compare(clientVersion, templateSpecificationAndroid)
	} else if platform == modelContext.PlatformTypeIOS {
		return version.Compare(clientVersion, templateSpecificationIOS)
	} else if platform == modelContext.PlatformHarmonyApp {
		return true
	}
	return false
}

func (f *FillResponseLogic) adJSONStyle(zoneID int64, newStyle *string, xAdStyles map[string]string) bool {
	if !(newStyle == nil || *newStyle == "") {
		if zone.IsMIconZone(zoneID) {
			return true
		}
		if zone.IsAppStyleZone(zoneID) {
			_, ok := xAdStyles[*newStyle]
			return ok
		}
		return true
	} else if zone.IsNoneStyleCanAdJSONZoneIDs(zoneID) {
		return true
	}
	return false
}

func (f *FillResponseLogic) adJSONTemplate(newTemplate string) bool {
	return newTemplate != ""
}

func (f *FillResponseLogic) adJSONNewAsset(newAsset string) bool {
	return newAsset != ""
}

func (f *FillResponseLogic) appOnlyAdjsonVersion(platform int64, clientVersion string) bool {
	if platform == modelContext.PlatformTypeAndroid {
		return version.Compare(clientVersion, appAdjsonOnlyAndroid)
	} else if platform == modelContext.PlatformTypeIOS {
		return version.Compare(clientVersion, appAdjsonOnlyIOS)
	}
	return false
}
