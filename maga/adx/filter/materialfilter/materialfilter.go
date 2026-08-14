package materialfilter

import (
	"context"
	"slices"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

// @TYPE: filter
type MaterialFilter struct {
	*filter.TelemetryFilter
	blackImageURL *[]string
	quickAppList  *[]string
}

func (m *MaterialFilter) InitLogic(name string, config map[string]string) (any, error) {
	m.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	m.TelemetryFilterFunc = m.Filter
	if err := apollo.Monitoring("application", "black_img_url", apollo.ParseAsJSON[[]string], &m.blackImageURL); err != nil {
		log.Errorf(context.Background(), "monitoring black_img_url: %s", err)
	}
	if err := apollo.Monitoring("application", "quick_url_list", apollo.ParseAsJSON[[]string], &m.quickAppList); err != nil {
		log.Errorf(context.Background(), "monitoring quick_url_list: %s", err)
	}
	return m, nil
}

func (m *MaterialFilter) Filter(_ context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	zoneID := reqCtx.GetBizContext().ZoneID
	clientVersion := reqCtx.GetBizContext().ClientVersion
	productName := make([]string, 0, len(items))
	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !pandoraItem.IsFilter() {
			continue
		}
		if len(pandoraItem.Creatives) == 0 {
			pandoraItem.Reason = adxItem.ThirdNoCreative
			continue
		}
		reason := m.creativeFilter(pandoraItem.Creatives[0])
		if reason != adxItem.Ok {
			pandoraItem.Reason = reason
			continue
		}
		if !m.templateVersion(clientVersion, pandoraItem.TemplateVersion) {
			pandoraItem.Reason = adxItem.ThirdTemplateVersion
			continue
		}

		if pandoraItem.AdxDsp != nil && pandoraItem.AdxDsp.ID == adxdsp.TDspIDHuiChuan && pandoraItem.Creatives[0].GetPackageName() == "com.quark.browser" {
			pandoraItem.Reason = adxItem.ThirdHuichuan
			continue
		}
		if m.isBlackImgURL(pandoraItem.Creatives[0]) {
			pandoraItem.Reason = adxItem.ThirdBlackImage
			continue
		}
		if m.isQuickAPP(pandoraItem.Creatives[0]) {
			pandoraItem.Reason = adxItem.ThirdQuickApp
			continue
		}
		if strings.Contains(pandoraItem.Creatives[0].LandingURL, ".apk") {
			pandoraItem.Reason = adxItem.ThirdAPKLanding
			continue
		}
		if pandoraItem.AdxOrder.DealID == 30314875987080 || pandoraItem.AdxOrder.DealID == 30314883535112 {
			pandoraItem.Reason = adxItem.ThirdOnlyRequest
			continue
		}

		if zoneID != modelZone.AdZoneAppLaunch && pandoraItem.AdxOrder.GetSaleType() == adxorder.SaleTypeRTB && m.isImgSizeFilter(pandoraItem.Creatives[0]) {
			pandoraItem.Reason = adxItem.ThirdFeedVerticalIMG
			continue
		}
		if modelZone.IsRewardZone(zoneID) {
			if !m.rewardFilter(pandoraItem.Creatives[0], reqCtx.GetBizContext().PlatformType) {
				pandoraItem.Reason = adxItem.ThirdReward
				continue
			}
			if slices.Contains(productName, pandoraItem.Creatives[0].GetAPPName()) {
				pandoraItem.Reason = adxItem.ThirdRewardSameApp
				continue
			} else {
				productName = append(productName, pandoraItem.Creatives[0].GetAPPName())
			}
		}
	}
	return items, nil
}

func (m *MaterialFilter) isImgSizeFilter(creative *adxItem.Creative) bool {
	if creative.ImageRatioExt == nil || creative.ImageRatioExt.GetHeight() == 0 || creative.ImageRatioExt.GetWidth() == 0 {
		return false
	}
	return creative.ImageRatioExt.GetHeight() > creative.ImageRatioExt.GetWidth()
}

func (m *MaterialFilter) creativeFilter(creative *adxItem.Creative) string {
	for _, validate := range creative.CreativeValidates {
		reason := validate()
		if reason != adxItem.Ok {
			return reason
		}
	}
	return adxItem.Ok
}

func (m *MaterialFilter) rewardFilter(creative *adxItem.Creative, platform int64) bool {
	if creative.GetAPPName() == "" {
		return false
	}
	if platform == modelContext.PlatformTypeIOS {

		if creative.GetDeepURL() != "" {
			return true
		}
		return strings.HasPrefix(creative.LandingURL, "https://itunes.apple.com") || strings.HasPrefix(creative.LandingURL, "https://apps.apple.com/")
	}

	if creative.GetDeepURL() == "" && creative.GetPackageName() == "" {
		return false
	}
	return true
}

func (m *MaterialFilter) templateVersion(clientVersion string, templateVersion *string) bool {
	if templateVersion == nil {
		return true
	}
	if clientVersion == "" {
		return true
	}
	return version.Compare(clientVersion, typeconv.ToValue(templateVersion))
}

func (m *MaterialFilter) isBlackImgURL(creative *adxItem.Creative) bool {
	blackImages := m.blackImageURL
	if blackImages == nil || len(*blackImages) == 0 {
		return false
	}

	if creative.Image != nil && *creative.Image != "" {
		return slices.Contains(*blackImages, *creative.Image)
	}

	if len(creative.Gallery) > 0 {
		for _, image := range creative.Gallery {
			if image.URL == "" {
				continue
			}
			if slices.Contains(*blackImages, image.URL) {
				return true
			}
		}
	}
	return false
}

func (m *MaterialFilter) isQuickAPP(creative *adxItem.Creative) bool {
	quickAppList := m.quickAppList
	if quickAppList == nil || len(*quickAppList) == 0 {
		return false
	}
	if creative.GetDeepURL() == "" {
		return false
	}
	for _, startWithqLink := range *quickAppList {
		if strings.HasPrefix(creative.GetDeepURL(), startWithqLink) {
			return true
		}
	}
	return false
}
