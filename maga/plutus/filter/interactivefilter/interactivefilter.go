package interactivefilter

import (
	"context"
	"slices"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	gxbCheckVersionMin = "7.12.0"
)

type InteractiveFilter struct {
	*filter.TelemetryFilter
}

func NewInteractiveFilter(
	name string,
	config map[string]string,
) *InteractiveFilter {
	f := &InteractiveFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *InteractiveFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *InteractiveFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	var zmInteractTypes []string
	if zmInteractType := requestCtx.GetBizContext().Headers["zm_interact_types"]; zmInteractType != "" {
		zmInteractTypes = strings.Split(zmInteractType, ",")
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	clientVersion := requestCtx.GetBizContext().ClientVersion
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.checkInteractive(ctx, item, zoneID, clientVersion, zmInteractTypes) {
			ret = append(ret, item)
		}
	}
	return ret, nil
}

func (f *InteractiveFilter) checkInteractive(ctx context.Context, item *model.FrameItem, adZoneID int64, appVersion string, zmInteractTypes []string) bool {
	return f.checkGxbAppInfo(ctx, item, adZoneID, appVersion) && f.checkVideo(ctx, item) && f.checkDreamInteractType(item, adZoneID, zmInteractTypes)
}

func (f *InteractiveFilter) checkVideo(ctx context.Context, item *model.FrameItem) bool {
	if videoID := plutusModel.GetVideoID(ctx, item); videoID > 0 && plutusModel.GetVideo(ctx, item) == nil {
		return false
	}
	return true
}

func (f *InteractiveFilter) checkDreamInteractType(item *model.FrameItem, adZoneID int64, interactTypes []string) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if !zone.IsZhiMengZone(adZoneID) || len(interactTypes) == 0 || pandoraItem.IndexAd == nil {
		return true
	}
	return slices.Contains(interactTypes, f.getDreamInteractType(item))
}

func (f *InteractiveFilter) getDreamInteractType(item *model.FrameItem) string {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.CreativeInfo.Deeplink != "" {
		return "4"
	}
	switch pandoraItem.IndexAd.GetTargetType() {
	case creativedb.TargetTypeAndroid, creativedb.TargetTypeIOS:
		return "1"
	case creativedb.TargetTypeLandingURL:
		return "2"
	case creativedb.TargetTypeQuickApp:
		return "3"
	case creativedb.TargetTypeDeeplink:
		return "4"
	}
	return ""
}

func (f *InteractiveFilter) checkGxbAppInfo(ctx context.Context, item *model.FrameItem, adZoneID int64, appVersion string) bool {
	if !zone.IsZhiMengZone(adZoneID) && !version.Compare(appVersion, gxbCheckVersionMin) {
		return true
	}
	if plutusModel.GetIndexAd(ctx, item).GetTargetType() != creativedb.TargetTypeAndroid {
		return true
	}

	appInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).AndroidAppInfo
	if appInfo == nil {
		return false
	}
	return appInfo.GetAppPermissionsURL() != "" &&
		appInfo.GetAppPrivacyURL() != "" &&
		appInfo.GetAppVersion() != "" &&
		appInfo.GetDeveloper() != "" &&
		appInfo.GetAppName() != ""
}
