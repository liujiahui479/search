package upstream

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxorderdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirdadzonedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/zhuhutemplatedb"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxthirdadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	modelThird "git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

// @TYPE: user
type Upstream struct {
	*user.Logger
	AdxThird        *adxthirddb.AdxThird                                        `inject:"adx_third"`
	AdxOrderKV      db.KV[adxorderdb.Key, []*adxorder.AdxOrder]                 `inject:"adx_order_kv"`
	AdxDspKV        db.KV[int64, *adxdsp.AdxDsp]                                `inject:"adx_dsp_kv"`
	AdxThirdAdZone  db.KV[adxthirdadzonedb.Key, *adxthirdadzone.AdxThirdAdZone] `inject:"adx_third_ad_zone_kv"`
	ZhiHuTemplateKV db.KV[zhuhutemplatedb.Key, *template.ZhiHuTemplate]         `inject:"zhihu_template_kv"`
}

func (u *Upstream) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = user.NewLogger(name, config)
	u.LogFunc = u.Upstream
	return u, nil
}
func (u *Upstream) Upstream(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	modelCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	previewUpstream := u.preview(ctx, requestCtx, user)
	zhiHuAdZone := adxCtx.ZhihuAdZone
	if zhiHuAdZone == nil {
		log.Errorf(ctx, "zhihu ad zone not found, zoneID: %d", modelCtx.ZoneID)
		return nil
	}

	upstreams := zhiHuAdZone.Info.UpstreamSequence()

	if modelCtx.ZoneID == zone.AdZoneAppAnswerNewBig && modelCtx.ContentMeta.ContentLen <= 100 {
		upstreams = [][]string{
			{adxorder.UpstreamGlory},
			{adxorder.UpstreamPlutus},
			{adxorder.UpstreamPlutusBottom},
		}
	}

	if len(adxCtx.FlowType) > 0 {
		if adxCtx.ZhihuDealID > 0 {
			upstreams = [][]string{{adxorder.UpstreamAdxPD}}
		} else {
			upstreams = [][]string{{adxorder.UpstreamGlory}}
		}
	}

	if modelCtx.Prefetch && modelCtx.ZoneID == zone.AdZoneAppFeed {
		upstreams = [][]string{
			{adxorder.UpstreamGlory},
			{adxorder.UpstreamGloryBottom},
		}
	}

	if modelCtx.PlatformType == modelContext.PlatformHarmonyApp {
		switch modelCtx.ZoneID {
		case zone.AdZoneShortContainerArticle, zone.AdZoneShortContainerAnswer:
			upstreams = [][]string{
				{adxorder.UpstreamZPlus},
			}
		case zone.AdZoneAppLaunch, zone.AdZoneAppSearchPage, zone.AdZoneBillboard3, zone.AdZoneBillboard8, zone.AdZoneAd8, zone.AdZoneAd105, zone.AdZoneTopStoryBanner, zone.AdZoneAd30, zone.AdZoneArticleBottom:
			upstreams = [][]string{
				{adxorder.UpstreamGlory, adxorder.UpstreamPlutus, adxorder.UpstreamAdxPD},
			}
		}
	}
	if requestCtx.GetBizContext().ZoneID == zone.AdZoneAppRewardVideo {
		upstreams = [][]string{}
	}

	if adxContext.AdxContext(requestCtx.GetBizContext().Pandora).TopStoryExp {
		excludeBusiness := modelCtx.Headers["exclude_business"]
		if excludeBusiness == "zplus" {
			upstreams = [][]string{
				{adxorder.UpstreamGlory, adxorder.UpstreamPlutus, adxorder.UpstreamAdxPD},
				{adxorder.UpstreamPlutusBottom},
			}
		} else if excludeBusiness == "ad" {
			upstreams = [][]string{
				{adxorder.UpstreamZPlus},
			}
		} else {
			upstreams = [][]string{
				{adxorder.UpstreamGlory, adxorder.UpstreamPlutus, adxorder.UpstreamAdxPD, adxorder.UpstreamZPlus},
				{adxorder.UpstreamPlutusBottom},
			}
		}
	}
	upstreams = u.prefetchUpstreams(modelCtx.ZoneID, modelCtx.Prefetch, upstreams)
	upstreams = append([][]string{previewUpstream}, upstreams...)
	adxCtx.Upstreams = upstreams
	return nil
}

func (u *Upstream) preview(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) []string {
	var defaultUpstream []string
	if requestCtx.GetBizContext().Preview == nil {
		return defaultUpstream
	}
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	preview := requestCtx.GetBizContext().Preview
	if preview == nil || preview.AdPreview == 0 {
		return defaultUpstream
	}
	requestCtx.GetBizContext().IsDebug = true
	adxCtx.IsPreview = true
	adxCtx.IsTestUser = true
	adxCtx.PreviewCreativeKey = preview.CacheCreativeID
	adxCtx.PreviewDate = preview.QueryDate
	switch preview.AdPreview {
	case modelContext.AdPreviewGlory:
		return []string{adxorder.UpstreamGlory}
	case modelContext.AdPreviewPlutus:
		return []string{adxorder.UpstreamPlutus}
	case modelContext.AdPreviewZPlus:
		return []string{adxorder.UpstreamZPlus}
	case modelContext.AdPreviewDSP, modelContext.AdPreviewMockTrial:
		if preview.AdPreview == modelContext.AdPreviewMockTrial && preview.AdxCreativeID != "" && preview.DspID > 0 {
			adxCtx.MockPreviewCreativeKey = fmt.Sprintf("%d:%s", preview.DspID, preview.AdxCreativeID)
		}
		orderInfo, _ := u.AdxOrderKV.Get(ctx, adxorderdb.Key{
			DspID:  preview.DspID,
			DealID: preview.DealID,
			ZoneID: preview.AdZoneID,
		})
		if len(orderInfo) == 0 {
			return defaultUpstream
		}
		dspInfo, _ := u.AdxDspKV.Get(ctx, orderInfo[0].DspID)
		if dspInfo == nil {
			return defaultUpstream
		}
		adxThird, _ := u.AdxThirdAdZone.Get(ctx, adxthirdadzonedb.Key{
			DspID:    dspInfo.ID,
			ZoneID:   requestCtx.GetBizContext().ZoneID,
			Platform: requestCtx.GetBizContext().PlatformType,
			ThZoneID: orderInfo[0].GetThirdZID(),
		})

		orderTemplateName := orderInfo[0].Extension.GetExtensionTemplateName()
		var orderTemplate *template.ZhiHuTemplate
		if orderTemplateName != "" {

			orderTemplate, _ = u.ZhiHuTemplateKV.Get(ctx, zhuhutemplatedb.Key{
				System:       dspInfo.System,
				TemplateName: orderTemplateName,
			})

			style := orderInfo[0].Extension.GetExtensionNewStyle(requestCtx.GetBizContext().Location)
			if style != nil && orderTemplate != nil {
				orderTemplate.NewStyle = *style
			}
		}
		adxCtx.PreviewThirdRecallers = modelThird.NewThirdRecaller(u.AdxThird.RecallAds, dspInfo, orderInfo[0], adxThird, orderTemplate, nil)
		return []string{adxorder.UpstreamAdxPD}
	}
	return defaultUpstream
}

func (u *Upstream) prefetchUpstreams(zoneID int64, prefetch bool, upstreams [][]string) [][]string {
	if !adxModel.IsLaunchPrefetch(zoneID, prefetch) {
		return upstreams
	}
	prefetchUpstreams := make([]string, 0, len(upstreams))
	for _, upstream := range upstreams {
		prefetchUpstreams = append(prefetchUpstreams, upstream...)
	}
	return [][]string{prefetchUpstreams}
}
