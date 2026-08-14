package contextfeaturehandler

import (
	"context"
	"net"
	"slices"
	"time"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	feature_context "git.in.zhihu.com/pb-go/feature-schema-proto/feature/context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusfeature "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/feature"

	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

type fieldSetter func(value string)
type headerFieldSetter struct {
	key    string
	setter func(value string)
}

type ContextFeatureHandler struct {
	Bundle7DStatsFeatureKV db.KV[string, *plutusfeature.StatsFeature]
	Bundle1DStatsFeatureKV db.KV[string, *plutusfeature.StatsFeature]
	holiday                *[]string
}

func NewContextFeatureHandler(bundle7DStatsFeatureKV, bundle1DStatsFeatureKV db.KV[string, *plutusfeature.StatsFeature], holiday *[]string) *ContextFeatureHandler {
	return &ContextFeatureHandler{
		Bundle7DStatsFeatureKV: bundle7DStatsFeatureKV,
		Bundle1DStatsFeatureKV: bundle1DStatsFeatureKV,
		holiday:                holiday,
	}
}

func (h *ContextFeatureHandler) GenerateContextFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *feature.ContextInfo {
	return &feature.ContextInfo{
		EffectLeagueContext: h.getEffectLeagueContext(ctx, requestCtx, user),
	}
}

func (h *ContextFeatureHandler) getEffectLeagueContext(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *feature_context.EffectLeagueContext {
	bizCtx := requestCtx.GetBizContext()
	pandoraCtx := plutusContext.PlutusContext(bizCtx.Pandora)
	effectLeagueContext := &feature_context.EffectLeagueContext{
		AppId:        cast.ToString(bizCtx.ChannelID),
		BundleId:     bizCtx.BundleID,
		AppVersion:   bizCtx.BundleVersion,
		SlotId:       bizCtx.ThirdZoneID,
		SourceType:   bizCtx.MediaSourceType,
		RequestId:    requestCtx.GetBizContext().PVID,
		OsVersion:    user.GetBizUser().DeviceInfo.OsVersion,
		Os:           cast.ToString(bizCtx.PlatformType),
		Ip:           bizCtx.UserIP,
		NetworkType:  cast.ToString(user.GetBizUser().DeviceInfo.Network),
		Carrier:      pandoraCtx.OperatorType,
		CityCode:     cast.ToString(bizCtx.CityCode),
		ProvinceCode: h.getProvinceCode(bizCtx.CityCode),
		IpType:       h.getIpType(bizCtx.UserIP),
		Hour:         cast.ToString(time.Now().Hour()),
	}

	header := requestCtx.GetBizContext().Headers

	var headerFields = []headerFieldSetter{
		{"media_avg_cpm", func(v string) { effectLeagueContext.TuMediaAvgCpm = cast.ToInt64(v) }},
		{"media_cpc_thr", func(v string) { effectLeagueContext.TuMediaCpcThr = cast.ToInt64(v) }},
		{"media_cpm_thr", func(v string) { effectLeagueContext.TuMediaCpmThr = cast.ToInt64(v) }},
		{"mid_cpc_thr", func(v string) { effectLeagueContext.TuMidCpcThr = cast.ToInt64(v) }},
		{"mid_cpm_thr", func(v string) { effectLeagueContext.TuMidCpmThr = cast.ToInt64(v) }},
		{"media_avg_cpc", func(v string) { effectLeagueContext.TuMediaAvgCpc = cast.ToInt64(v) }},
		{"minimum_cpc", func(v string) { effectLeagueContext.TuMinimumCpc = cast.ToInt64(v) }},
		{"low_cpc_thr", func(v string) { effectLeagueContext.TuLowCpcThr = cast.ToInt64(v) }},
		{"low_cpm_thr", func(v string) { effectLeagueContext.TuLowCpmThr = cast.ToInt64(v) }},
	}
	for _, field := range headerFields {
		if value, ok := header[field.key]; ok && value != "" && cast.ToInt64(value) != 0 {
			field.setter(value)
			effectLeagueContext.TuTag = append(effectLeagueContext.TuTag, field.key)
		}
	}

	bundle7DStatsFeature, _ := h.Bundle7DStatsFeatureKV.Get(ctx, bizCtx.BundleID)
	bundle1DStatsFeature, _ := h.Bundle1DStatsFeatureKV.Get(ctx, bizCtx.BundleID)

	t := requestCtx.GetBizContext().Timestamp
	now := t.Unix()
	var last7DStats *common.EffectLeagueFunnelWindowCounts
	var lastViewAgo, lastClickAgo, lastArouseAgo, lastConversionAgo int64
	if bundle7DStatsFeature != nil {
		last7DStats = &common.EffectLeagueFunnelWindowCounts{
			ViewCnt:               bundle7DStatsFeature.View,
			ViewNoClickCnt:        bundle7DStatsFeature.View - bundle7DStatsFeature.Click,
			ClickCnt:              bundle7DStatsFeature.Click,
			ClickNoArouseCnt:      bundle7DStatsFeature.Click - bundle7DStatsFeature.QuickArouseSuccess,
			ArouseCnt:             bundle7DStatsFeature.QuickArouseRequest,
			ArouseNoConversionCnt: bundle7DStatsFeature.QuickArouseRequest - bundle7DStatsFeature.QuickArouseSuccess,
			ConversionCnt:         bundle7DStatsFeature.QuickArouseSuccess,
		}
		lastViewAgo = now - bundle7DStatsFeature.LastViewTimeStamp
		lastClickAgo = now - bundle7DStatsFeature.LastClickTimeStamp
		lastArouseAgo = now - bundle7DStatsFeature.LastQuickArouseRequestTimeStamp
		lastConversionAgo = now - bundle7DStatsFeature.LastQuickArouseSuccessTimeStamp
	}
	var last1DStats *common.EffectLeagueFunnelWindowCounts
	if bundle1DStatsFeature != nil {
		last1DStats = &common.EffectLeagueFunnelWindowCounts{
			ViewCnt:               bundle1DStatsFeature.View,
			ViewNoClickCnt:        bundle1DStatsFeature.View - bundle1DStatsFeature.Click,
			ClickCnt:              bundle1DStatsFeature.Click,
			ClickNoArouseCnt:      bundle1DStatsFeature.Click - bundle1DStatsFeature.QuickArouseSuccess,
			ArouseCnt:             bundle1DStatsFeature.QuickArouseRequest,
			ArouseNoConversionCnt: bundle1DStatsFeature.QuickArouseRequest - bundle1DStatsFeature.QuickArouseSuccess,
			ConversionCnt:         bundle1DStatsFeature.QuickArouseSuccess,
		}
	}

	effectLeagueContext.BundleSideStats = &common.EffectLeagueFunnelSideStats{
		Last_1D:           last1DStats,
		Last_7D:           last7DStats,
		LastViewAgo:       lastViewAgo,
		LastClickAgo:      lastClickAgo,
		LastArouseAgo:     lastArouseAgo,
		LastConversionAgo: lastConversionAgo,
	}

	effectLeagueContext.ChannelType = cast.ToString(pandoraCtx.MediaType)
	effectLeagueContext.DayOfWeek = h.dayOfWeek(t)
	effectLeagueContext.IsWeekend = h.isWeekend(t)
	effectLeagueContext.IsHoliday = h.isHoliday(t)
	effectLeagueContext.ThirdZoneType = h.thirdZoneTypeFromHeaders(header)
	effectLeagueContext.TrafficSource = h.trafficSource(bizCtx.ZoneID)
	effectLeagueContext.BundleType = h.bundleTypeFromHeaders(header)

	return effectLeagueContext
}

func (h *ContextFeatureHandler) dayOfWeek(t time.Time) string {
	weekday := t.Weekday()
	return weekday.String()
}

func (h *ContextFeatureHandler) isWeekend(t time.Time) int64 {
	weekday := t.Weekday()
	if weekday == time.Saturday || weekday == time.Sunday {
		return 1
	}
	return 0
}

func (h *ContextFeatureHandler) isHoliday(t time.Time) int64 {
	if slices.Contains(*h.holiday, t.Format("20060102")) {
		return 1
	}
	return 0
}

func (h *ContextFeatureHandler) getProvinceCode(cityCode int64) string {
	if cityCode == 0 {
		return "0"
	}
	return cast.ToString(cityCode / 10000 * 10000)
}

func (h *ContextFeatureHandler) getIpType(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "3"
	}
	if parsed.To4() != nil {
		return "1"
	}
	return "2"
}

func (h *ContextFeatureHandler) trafficSource(zoneID int64) int64 {
	const adZoneLeague = int64(10005)
	if zoneID == adZoneLeague {
		return 2
	}
	return 1
}

func (h *ContextFeatureHandler) thirdZoneTypeFromHeaders(headers map[string]string) string {
	if headers == nil {
		return ""
	}
	if v := headers["zone_type"]; v != "" {
		return v
	}
	return ""
}

func (h *ContextFeatureHandler) bundleTypeFromHeaders(headers map[string]string) string {
	if headers == nil {
		return ""
	}
	if v := headers["bundle_type"]; v != "" {
		return v
	}
	return ""
}
