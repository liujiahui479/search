package contentfeaturehandler

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	featureCommon "git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	featureContent "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/effectcreativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusFeature "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/feature"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type ContentFeatureHandler struct {
	Creative7DStatsFeatureKV   db.KV[int64, *plutusFeature.StatsFeature]
	Advertiser7DStatsFeatureKV db.KV[int64, *plutusFeature.StatsFeature]
	Creative1DStatsFeatureKV   db.KV[int64, *plutusFeature.StatsFeature]
	Advertiser1DStatsFeatureKV db.KV[int64, *plutusFeature.StatsFeature]

	CreativeEffectRollingKV db.BatchKV[int64, *effectcreativedb.CreativeRollingStats]
}

func NewLeagueFeatureHandler(
	creative7DStatsFeatureKV, advertiser7DStatsFeatureKV, creative1DStatsFeatureKV, advertiser1DStatsFeatureKV db.KV[int64, *plutusFeature.StatsFeature],
	creativeEffectRollingKV db.BatchKV[int64, *effectcreativedb.CreativeRollingStats],
) *ContentFeatureHandler {
	return &ContentFeatureHandler{
		Creative7DStatsFeatureKV:   creative7DStatsFeatureKV,
		Advertiser7DStatsFeatureKV: advertiser7DStatsFeatureKV,
		Creative1DStatsFeatureKV:   creative1DStatsFeatureKV,
		Advertiser1DStatsFeatureKV: advertiser1DStatsFeatureKV,
		CreativeEffectRollingKV:    creativeEffectRollingKV,
	}
}

func (h *ContentFeatureHandler) IsNeedItem(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp && requestCtx.GetBizContext().ZoneID == zone.AdZoneZhiMengFeed {
		return true
	}
	return false
}

func (h *ContentFeatureHandler) GenerateItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, item *model.FrameItem, rollPre *effectcreativedb.CreativeRollingStats) *feature.ContentInfo {
	now := requestCtx.GetBizContext().Timestamp.Unix()
	creativeID := plutusModel.GetCreativeID(ctx, item)
	advertiserID := plutusModel.GetUserID(ctx, item)
	creativeIDStr := strconv.FormatInt(creativeID, 10)
	advertiserIDStr := strconv.FormatInt(advertiserID, 10)

	indexAd := plutusModel.GetIndexAd(ctx, item)
	rt, off := h.rollingEffectStats(ctx, item, rollPre)

	effectLeagueItem := &featureContent.EffectLeagueItem{
		CreativeId:             creativeIDStr,
		AdId:                   cast.ToString(plutusModel.GetAdID(ctx, item)),
		CampaignId:             cast.ToString(plutusModel.GetCampaignID(ctx, item)),
		AdvertiserId:           advertiserIDStr,
		ProductId:              cast.ToString(indexAd.GetProductUUID()),
		AgentId:                cast.ToString(indexAd.GetAgentID()),
		TemplateId:             cast.ToString(plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_()),
		IndustryId:             cast.ToString(indexAd.GetIndustryID()),
		CreativeFirstCategory:  creativeCategoryID(indexAd, 1),
		CreativeSecondCategory: creativeCategoryID(indexAd, 2),
		CreativeKeyword:        h.creativeKeyword(ctx, item, indexAd),
		CreativeTerm:           creativeTerm(indexAd),
		LandingType:            h.getLandingType(ctx, item),
		CostType:               cast.ToString(plutusModel.GetBidType(ctx, item)),
		CreativeSideStats:      h.creativeSideStats(ctx, now, creativeID),
		AdvertiserSideStats:    h.advertiserSideStats(ctx, now, advertiserID),
		OcpxGoal:               indexAd.GetOcpcGoal(),
		IsColdStart:            0,
		StaticAttr:             h.staticAttr(ctx, item),
		RealtimeStats:          rt,
		OfflineStats:           off,
		IsNewCreative:          h.isNewCreative(ctx, now, item),
	}

	return &feature.ContentInfo{
		EffectLeagueItem: effectLeagueItem,
	}
}

func (h *ContentFeatureHandler) creativeSideStats(ctx context.Context, now int64, creativeID int64) *featureCommon.EffectLeagueFunnelSideStats {
	win7D, _ := h.Creative7DStatsFeatureKV.Get(ctx, creativeID)
	win1D, _ := h.Creative1DStatsFeatureKV.Get(ctx, creativeID)
	return h.funnelSideStats(now, win1D, win7D)
}

func (h *ContentFeatureHandler) advertiserSideStats(ctx context.Context, now int64, advertiserID int64) *featureCommon.EffectLeagueFunnelSideStats {
	win7D, _ := h.Advertiser7DStatsFeatureKV.Get(ctx, advertiserID)
	win1D, _ := h.Advertiser1DStatsFeatureKV.Get(ctx, advertiserID)
	return h.funnelSideStats(now, win1D, win7D)
}

func (h *ContentFeatureHandler) funnelSideStats(now int64, win1D, win7D *plutusFeature.StatsFeature) *featureCommon.EffectLeagueFunnelSideStats {
	s := &featureCommon.EffectLeagueFunnelSideStats{
		Last_1D: h.funnelWindowCountsFromStats(win1D),
		Last_7D: h.funnelWindowCountsFromStats(win7D),
	}
	if win7D != nil {
		s.LastViewAgo = now - win7D.LastViewTimeStamp
		s.LastClickAgo = now - win7D.LastClickTimeStamp
		s.LastArouseAgo = now - win7D.LastQuickArouseRequestTimeStamp
		s.LastConversionAgo = now - win7D.LastQuickArouseSuccessTimeStamp
	}
	return s
}

func (h *ContentFeatureHandler) funnelWindowCountsFromStats(sf *plutusFeature.StatsFeature) *featureCommon.EffectLeagueFunnelWindowCounts {
	if sf == nil {
		return nil
	}
	return &featureCommon.EffectLeagueFunnelWindowCounts{
		ViewCnt:               sf.View,
		ViewNoClickCnt:        sf.View - sf.Click,
		ClickCnt:              sf.Click,
		ClickNoArouseCnt:      sf.Click - sf.QuickArouseSuccess,
		ArouseCnt:             sf.QuickArouseRequest,
		ArouseNoConversionCnt: sf.QuickArouseRequest - sf.QuickArouseSuccess,
		ConversionCnt:         sf.QuickArouseSuccess,
	}
}

func (h *ContentFeatureHandler) GenerateAdFeature(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, item *model.FrameItem) *ad.CreativeInfo {
	return nil
}

func (h *ContentFeatureHandler) getLandingType(ctx context.Context, item *model.FrameItem) string {
	plutusItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if plutusItem.CreativeInfo.DeepURL != "" {
		return creativedb.LandingTypeDeepLink
	}
	return creativedb.LandingTypeH5
}

func (h *ContentFeatureHandler) isNewCreative(ctx context.Context, now int64, item *model.FrameItem) int64 {
	const newCreativeWindowSec = int64(48 * 3600)
	var createTS int64
	if ci := plutusModel.GetCreativeInfo(ctx, item); ci != nil && ci.CreativeCreateTime > 0 {
		createTS = ci.CreativeCreateTime
	}
	if createTS <= 0 || createTS > now {
		return 0
	}
	if now-createTS < newCreativeWindowSec {
		return 1
	}
	return 0
}

func creativeCategoryID(ad *plutus_adindex_thrift.Ad, tier int) string {
	if ad == nil {
		return ""
	}
	switch tier {
	case 1:
		if ad.IsSetCategoryID() {
			return cast.ToString(ad.GetCategoryID())
		}
	case 2:
		if ad.IsSetSubCategoryID() {
			return cast.ToString(ad.GetSubCategoryID())
		}
	}
	return ""
}

func creativeTerm(ad *plutus_adindex_thrift.Ad) string {
	if ad == nil {
		return ""
	}
	terms := ad.GetSearchTerms()
	if len(terms) == 0 {
		return ""
	}
	parts := make([]string, 0, len(terms))
	for _, st := range terms {
		if st != nil && st.GetTerm() != "" {
			parts = append(parts, st.GetTerm())
		}
	}
	return strings.Join(parts, ",")
}

func (h *ContentFeatureHandler) creativeKeyword(ctx context.Context, item *model.FrameItem, ad *plutus_adindex_thrift.Ad) string {
	if ad != nil {
		if kws := ad.GetKeywords(); len(kws) > 0 {
			return strings.Join(kws, ",")
		}
		if ad.IsSetIntentionKeyword() {
			if ik := ad.GetIntentionKeyword(); ik != nil && ik.GetKeyword() != "" {
				return ik.GetKeyword()
			}
		}
		if ad.IsSetRealtimeKeywords() {
			if rk := ad.RealtimeKeywords; rk != nil && rk.GetKeyword() != "" {
				return rk.GetKeyword()
			}
		}
	}
	ic := plutusModel.GetIndexCreative(ctx, item)
	if ic != nil {
		if sw := ic.GetSearchWords(); len(sw) > 0 {
			return strings.Join(sw, ",")
		}
	}
	return ""
}

func (h *ContentFeatureHandler) staticAttr(ctx context.Context, item *model.FrameItem) *featureContent.EffectLeagueItemStaticAttr {
	pi := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	tpl := plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_()
	ci := plutusModel.GetCreativeInfo(ctx, item)

	materialType := h.materialType(tpl, ci, pi)
	tags := make([]string, 0, 2)
	if materialType != "" && materialType != "unknown" {
		tags = append(tags, materialType)
	}
	if tpl == creativedb.TemplateVerticalVideo || tpl == creativedb.TemplateVerticalVideoV2 {
		tags = append(tags, "vertical")
	}

	var videoDur int64
	if materialType == "video" {
		videoDur = h.videoDurationFromVideoMeta(pi.Video)
	}

	if materialType == "unknown" && len(tags) == 0 && videoDur == 0 {
		return nil
	}
	return &featureContent.EffectLeagueItemStaticAttr{
		MaterialTags:  tags,
		MaterialType:  materialType,
		VideoDuration: videoDur,
	}
}

func (h *ContentFeatureHandler) materialType(templateName string, ci *creativedb.AdCreativeInfo, pi *plutusItem.Item) string {
	tpl := templateName
	switch {
	case creativedb.IsVideoLaunch(tpl) || creativedb.NewTemplateIsVideo(tpl):
		return "video"
	case tpl == creativedb.TemplateCardAppFeedWord || tpl == creativedb.TemplateWord || tpl == creativedb.TemplateWebWordFeed:
		return "word"
	case tpl == creativedb.TemplateLaunchGif:
		return "gif"
	case tpl == creativedb.TemplateHaveLive || tpl == creativedb.TemplateNoLive:
		return "live"
	case tpl == creativedb.TemplateWindowAppFeed:
		return "window"
	}
	if ci != nil {
		if ci.AssetStruct.Video.ID != "" {
			return "video"
		}
		if ci.AssetStruct.VerticalVideo != nil && ci.AssetStruct.VerticalVideo.ID != "" {
			return "video"
		}
		for _, iv := range ci.AssetStruct.ImageVideos {
			if iv.Video.ID != "" {
				return "video"
			}
		}
	}
	if pi.VideoID != 0 || pi.Video != nil {
		return "video"
	}
	if tpl != "" {
		return "image"
	}
	return "unknown"
}

func (h *ContentFeatureHandler) videoDurationFromVideoMeta(vm *video_board_thrift.VideoMeta) int64 {
	if vm == nil {
		return 0
	}
	roundDur := func(d float64) int64 {
		if d <= 0 {
			return 0
		}
		return int64(d + 0.5)
	}
	if vm.IsSetVideoMedia() && vm.GetVideoMedia().IsSetDuration() {
		if sec := roundDur(vm.GetVideoMedia().GetDuration()); sec > 0 {
			return sec
		}
	}
	if vm.IsSetVideoTrial() && vm.GetVideoTrial().IsSetDuration() {
		if sec := roundDur(vm.GetVideoTrial().GetDuration()); sec > 0 {
			return sec
		}
	}
	if vm.IsSetVideoTrial() && vm.GetVideoTrial().IsSetPlayMedia() {
		for _, pm := range vm.GetVideoTrial().GetPlayMedia() {
			if pm != nil && pm.IsSetDuration() {
				if sec := roundDur(pm.GetDuration()); sec > 0 {
					return sec
				}
			}
		}
	}
	for _, pm := range vm.GetPlayMedia() {
		if pm != nil && pm.IsSetDuration() {
			if sec := roundDur(pm.GetDuration()); sec > 0 {
				return sec
			}
		}
	}
	if vm.IsSetHevcPlayMedia() {
		for _, pm := range vm.GetHevcPlayMedia() {
			if pm != nil && pm.IsSetDuration() {
				if sec := roundDur(pm.GetDuration()); sec > 0 {
					return sec
				}
			}
		}
	}
	return 0
}

func (h *ContentFeatureHandler) rollingEffectStats(_ context.Context, item *model.FrameItem, rollPre *effectcreativedb.CreativeRollingStats) (*featureContent.EffectLeagueItemRealtimeStats, *featureContent.EffectLeagueItemOfflineStats) {
	if rollPre == nil {
		return nil, nil
	}
	return h.buildRealtimeStats(item, rollPre), h.buildOfflineStats(rollPre)
}

func (h *ContentFeatureHandler) buildRealtimeStats(item *model.FrameItem, r *effectcreativedb.CreativeRollingStats) *featureContent.EffectLeagueItemRealtimeStats {
	return &featureContent.EffectLeagueItemRealtimeStats{
		Cost: &featureContent.EffectLeagueItemRealtimeFloatWindow{
			H1: r.Cost1H,
			H3: r.Cost3H,
		},
		View: &featureContent.EffectLeagueItemRealtimeWindow{
			H1: r.View1H,
			H3: r.View3H,
		},
		Click: &featureContent.EffectLeagueItemRealtimeWindow{
			H1: r.Click1H,
			H3: r.Click3H,
		},
		Activate: &featureContent.EffectLeagueItemRealtimeWindow{
			H1: r.Install1H,
			H3: r.Install3H,
		},
		Pay: &featureContent.EffectLeagueItemRealtimeWindow{
			H1: r.Payment1H,
			H3: r.Payment3H,
		},
		CurrentBid: h.getCurrentBid(plutusItem.PlutusItem(item.GetBizItem().Pandora)),
	}
}

func (h *ContentFeatureHandler) buildOfflineStats(r *effectcreativedb.CreativeRollingStats) *featureContent.EffectLeagueItemOfflineStats {
	return &featureContent.EffectLeagueItemOfflineStats{
		View:     h.offlineCntWindow(r.View1D, r.View3D, r.View7D, r.View30D),
		Click:    h.offlineCntWindow(r.Click1D, r.Click3D, r.Click7D, r.Click30D),
		Activate: h.offlineCntWindow(r.Install1D, r.Install3D, r.Install7D, r.Install30D),
		PayCnt:   h.offlineCntWindow(r.Payment1D, r.Payment3D, r.Payment7D, r.Payment30D),
		PayAmount: h.offlineRateWindow(
			r.PaymentAmt1D, r.PaymentAmt3D, r.PaymentAmt7D, r.PaymentAmt30D,
		),
		Cost: h.offlineRateWindow(
			r.Cost1D, r.Cost3D, r.Cost7D, r.Cost30D,
		),
		Ctr: h.offlineRateWindow(
			h.safeDivF(float64(r.Click1D), float64(r.View1D)),
			h.safeDivF(float64(r.Click3D), float64(r.View3D)),
			h.safeDivF(float64(r.Click7D), float64(r.View7D)),
			h.safeDivF(float64(r.Click30D), float64(r.View30D)),
		),
		ActivateRate: h.offlineRateWindow(
			h.safeDivF(float64(r.Install1D), float64(r.View1D)),
			h.safeDivF(float64(r.Install3D), float64(r.View3D)),
			h.safeDivF(float64(r.Install7D), float64(r.View7D)),
			h.safeDivF(float64(r.Install30D), float64(r.View30D)),
		),
		PayRate: h.offlineRateWindow(
			h.safeDivF(float64(r.Payment1D), float64(r.Install1D)),
			h.safeDivF(float64(r.Payment3D), float64(r.Install3D)),
			h.safeDivF(float64(r.Payment7D), float64(r.Install7D)),
			h.safeDivF(float64(r.Payment30D), float64(r.Install30D)),
		),
		Roi: h.offlineRateWindow(
			h.safeDivF(r.PaymentAmt1D, r.Cost1D),
			h.safeDivF(r.PaymentAmt3D, r.Cost3D),
			h.safeDivF(r.PaymentAmt7D, r.Cost7D),
			h.safeDivF(r.PaymentAmt30D, r.Cost30D),
		),
	}
}

func (h *ContentFeatureHandler) offlineCntWindow(d1, d3, d7, d30 int64) *featureContent.EffectLeagueItemOfflineIntWindow {
	return &featureContent.EffectLeagueItemOfflineIntWindow{D1: d1, D3: d3, D7: d7, D30: d30}
}

func (h *ContentFeatureHandler) offlineRateWindow(d1, d3, d7, d30 float64) *featureContent.EffectLeagueItemOfflineFloatWindow {
	return &featureContent.EffectLeagueItemOfflineFloatWindow{D1: d1, D3: d3, D7: d7, D30: d30}
}

func (h *ContentFeatureHandler) safeDivF(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func yuanToFen(yuan float64) int64 {
	if yuan <= 0 {
		return 0
	}
	return int64(yuan*100 + 0.5)
}

func (h *ContentFeatureHandler) getCurrentBid(pi *plutusItem.Item) float64 {
	switch pi.IndexAd.BidType {
	case plutusModel.BidTypeCPC, plutusModel.BidTypeCPM:
		return pi.IndexAd.GetBidPrice()
	case plutusModel.BidTypeOCPC, plutusModel.BidTypeOCPM:
		return pi.IndexAd.GetConversionPrice()
	default:
		return 0
	}
}
