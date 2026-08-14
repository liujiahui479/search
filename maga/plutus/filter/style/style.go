package style

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter/appversion"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

// @TYPE: filter
type StyleFilter struct {
	*filter.TelemetryFilter
}

func (s *StyleFilter) InitLogic(name string, config map[string]string) (any, error) {
	s.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	s.TelemetryFilterFunc = s.Filter
	return s, nil
}

type styleParam struct {
	xADStyle      map[string]string
	zoneID        int64
	platform      int64
	clientVersion string
	homePageType  string
	adNativeType  string
	location      string
}

func (s *StyleFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	param := &styleParam{
		xADStyle:      plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).XAdStyles,
		zoneID:        requestCtx.GetBizContext().ZoneID,
		platform:      requestCtx.GetBizContext().PlatformType,
		clientVersion: requestCtx.GetBizContext().ClientVersion,
		homePageType:  plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType,
		adNativeType:  requestCtx.GetBizContext().Headers["ad_native_type"],
		location:      plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Location,
	}
	if !s.needStyleFilter(param) {
		return items, nil
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if !s.check(ctx, item, param) {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}

func (s *StyleFilter) check(ctx context.Context, item *model.FrameItem, param *styleParam) bool {
	if appversion.IsStyle10(param.zoneID, param.clientVersion) && s.notStyle10(ctx, item, param) {
		return false
	}

	if zone.IsFrontEndStyleZoneIDs(param.zoneID) {
		return s.checkFrontEndStyle(ctx, item, param.zoneID)
	}
	if s.newStyleVersion(param.zoneID, param.platform, param.adNativeType, param.clientVersion) {
		return s.checkAppNewStyle(ctx, item, param)
	}
	return s.checkAppStyle(ctx, item, param)
}

func (s *StyleFilter) newStyleVersion(zoneID, platform int64, adNativeType, clientVersion string) bool {
	if zone.IsAdBottomNewPath(zoneID, adNativeType) {
		return true
	}
	switch platform {
	case modelContext.PlatformTypeAndroid:
		return version.Compare(clientVersion, VersionNewStyleAndroid)
	case modelContext.PlatformTypeIOS:
		return version.Compare(clientVersion, VersionNewStyleIOS)
	}
	return false
}

func (s *StyleFilter) notStyle10(
	ctx context.Context,
	item *model.FrameItem,
	param *styleParam,
) bool {
	style := plutusModel.GetCreativeInfo(ctx, item).Style.GetNewStyle(param.zoneID, param.homePageType)
	if style == nil || *style == "" {
		return false
	}
	return *style == "pbi_8_r_c" || *style == "pv_8_r_c"
}

func (s *StyleFilter) checkFrontEndStyle(
	ctx context.Context,
	item *model.FrameItem,
	zoneID int64,
) bool {
	if style := plutusModel.GetCreativeInfo(ctx, item).Style.GetNewStyle(zoneID, ""); style == nil || *style == "" {
		return false
	}
	return true
}

func (s *StyleFilter) needStyleFilter(param *styleParam) bool {
	if len(param.xADStyle) > 0 && zone.IsAdBottomNewPath(param.zoneID, param.adNativeType) {
		return true
	}
	if len(param.xADStyle) > 0 && zone.IsAppStyleZone(param.zoneID) {
		switch param.platform {
		case modelContext.PlatformTypeAndroid:
			return version.Compare(param.clientVersion, VersionStyleAndroid)
		case modelContext.PlatformTypeIOS:
			return version.Compare(param.clientVersion, VersionStyleIOS)
		}
	}
	return zone.IsFrontEndStyleZoneIDs(param.zoneID)
}

func (s *StyleFilter) checkAppNewStyle(
	ctx context.Context,
	item *model.FrameItem,
	param *styleParam,
) bool {
	infoStyle := plutusModel.GetCreativeInfo(ctx, item).Style.GetNewStyle(param.zoneID, param.location)
	if infoStyle == nil {
		return false
	}
	if _, ok := param.xADStyle[*infoStyle]; ok {
		return true
	}
	return false
}

func (s *StyleFilter) checkAppStyle(
	ctx context.Context,
	item *model.FrameItem,
	param *styleParam,
) bool {
	styleCacheMap := plutusModel.GetCreativeInfo(ctx, item).StyleCacheMap
	if styleCacheMap == nil {
		return true
	}

	adStyle, ok := styleCacheMap[param.zoneID]
	if !ok {
		return true
	}
	_, ok2 := param.xADStyle[adStyle]
	return ok2
}
