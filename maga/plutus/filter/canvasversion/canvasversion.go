package canvasversion

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"

	"git.in.zhihu.com/go/cafe/config"
)

type CanvasVersionFilter struct {
	*filter.TelemetryFilter
}

func (cv *CanvasVersionFilter) InitLogic(name string, config map[string]string) (any, error) {
	cv.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	cv.TelemetryFilterFunc = cv.Filter
	return cv, nil
}

func (cv *CanvasVersionFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	pc := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	canvasVersion := pc.CanvasVersion
	zoneID := requestCtx.GetBizContext().ZoneID
	isCanvasFilter := config.GetInt("542_canvas_version", 0)
	pc.CanvasVersion542 = int64(isCanvasFilter)
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if cv.check(requestCtx, item, canvasVersion, zoneID, int64(isCanvasFilter)) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (cv *CanvasVersionFilter) check(requestCtx *model.FrameRequestContext, item *model.FrameItem, canvasVersion string, zoneID, isCanvasFilter int64) bool {
	pi := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pi.CreativeInfo.CanvasRefType != creativedb.CreativeLandingTypeOnlyCanvas && pi.CreativeInfo.LandingURL != "" {
		return true
	}
	canvasData := pi.CreativeInfo.CanvasData
	if canvasData == nil || canvasData.CanvasLanding == nil {
		return false
	}

	if zone.IsNoneCanvasVersionZoneIDs(zoneID) || cv.checkMIconZone(requestCtx, item) {
		return true
	}
	if isCanvasFilter == 1 && cv.adZoneHotSearch(requestCtx, pi.CreativeInfo.CanvasRefType, zoneID, pi.CreativeInfo.LandingURL) {
		return true
	}
	if canvasVersion == "" {
		return false
	}
	return version.Compare(canvasVersion, canvasData.CanvasLanding.Version)
}

func (cv *CanvasVersionFilter) checkMIconZone(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	if !zone.IsMIconZone(requestCtx.GetBizContext().ZoneID) {
		return false
	}
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	return pandoraItem.CreativeInfo.LandingURL != "" || pandoraItem.CreativeInfo.MLandingURL != ""
}

func (cv *CanvasVersionFilter) adZoneHotSearch(requestCtx *model.FrameRequestContext, canvasRefType, zoneID int64, landingURL string) bool {
	osVersion := requestCtx.GetBizContext().ClientVersion

	if zoneID != modelZone.AdZoneHotSearch {
		return false
	}

	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid {
		return false
	}

	if canvasRefType != creativedb.CreativeLandingTypeOnlyCanvas {
		return false
	}

	if landingURL != "" {
		return false
	}

	if !version.Compare(osVersion, "10.39.0") {
		return false
	}
	return true
}
