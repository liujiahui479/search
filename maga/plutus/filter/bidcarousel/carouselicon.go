package bidcarousel

import (
	"fmt"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

const (
	minCarouselIconCount = 2
	maxCarouselIconCount = 4
)

func (b *BidCarousel) canIconCarousel(requestCtx *model.FrameRequestContext, itemCount int) bool {
	zoneID := requestCtx.GetBizContext().ZoneID
	if !zone.IsMIconZone(zoneID) {
		return false
	}
	if itemCount < 3 {
		statsd.Increment(fmt.Sprintf(metricCarousel, "icon", zoneID, "adcount"))
		return false
	}

	if requestCtx.GetBizContext().Headers["device_source"] != "oneid" {
		statsd.Increment(fmt.Sprintf(metricCarousel, "oneid", zoneID, "exp"))
		return false
	}
	return true
}
func (b *BidCarousel) consolidateIconAds(requestCtx *model.FrameRequestContext, items []*model.FrameItem) ([]*model.FrameItem, bool) {
	result := make([]*model.FrameItem, 0, len(items))
	zoneID := requestCtx.GetBizContext().ZoneID
	usedCreativeIDs := make(map[int64]bool, len(items))
	var isCarousel bool
	for i := 0; i < len(items); i++ {
		adItem := items[i]
		pandoraItem := plutusItem.PlutusItem(adItem.GetBizItem().Pandora)
		if usedCreativeIDs[adItem.GetBizItem().CreativeID] {
			continue
		}
		usedCreativeIDs[adItem.GetBizItem().CreativeID] = true
		if isCarousel || !b.canIcon(adItem, zoneID) {
			result = append(result, adItem)
			continue
		}

		carouselItems := b.getIconModelItems(items, i+1, usedCreativeIDs, zoneID, pandoraItem.IndexAd.GetProductName())
		if len(carouselItems) >= minCarouselIconCount {
			b.buildCarouselModelItems(requestCtx, adItem, carouselItems)
			isCarousel = true
		}
		result = append(result, adItem)
	}
	b.sortByEcpm(result)
	return result, isCarousel
}

func (b *BidCarousel) getIconModelItems(items []*model.FrameItem, startIndex int, usedCreativeIDs map[int64]bool, zoneID int64, parentProductName string) []*model.FrameItem {
	carousels := make([]*model.FrameItem, 0, maxCarouselIconCount)
	tmpUsedProductNames := make(map[string]bool, maxCarouselIconCount)
	for i := startIndex; i < len(items) && len(carousels) < maxCarouselIconCount; i++ {
		adItem := items[i]
		pandoraItem := plutusItem.PlutusItem(adItem.GetBizItem().Pandora)
		productName := pandoraItem.IndexAd.GetProductName()

		if parentProductName == productName || tmpUsedProductNames[productName] || usedCreativeIDs[adItem.GetBizItem().CreativeID] {
			continue
		}
		if !b.canIcon(adItem, zoneID) {
			continue
		}
		tmpUsedProductNames[productName] = true
		carousels = append(carousels, adItem)
	}
	if len(carousels) < minCarouselCount {
		return nil
	}
	for _, carousel := range carousels {
		usedCreativeIDs[carousel.GetBizItem().CreativeID] = true
	}
	return carousels
}

func (b *BidCarousel) canIcon(item *model.FrameItem, zoneID int64) bool {
	creativeID := item.GetBizItem().CreativeID
	creative := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	templateName := creative.IndexCreative.GetNewTemplateName_()
	if templateName != creativedb.TemplateVideoPlutus && templateName != creativedb.TemplateBigImage && templateName != creativedb.TemplateWord {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "icon", creativeID, "template"))
		return false
	}
	if b.Ray.EcpmLimit(item.GetBizItem().UserID) {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "icon", creativeID, "ray"))
		return false
	}
	if !slices.Contains([]string{creativedb.TargetTypeAndroid, creativedb.TargetTypeIOS}, creative.IndexAd.GetTargetType()) {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "icon", creativeID, "target_type"))
		return false
	}
	if creative.CreativeInfo.Style == nil {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "icon", creativeID, "style_nil"))
		return false
	}
	if carouselStyle := creative.CreativeInfo.Style.GetCarouselStyle(zoneID); carouselStyle == nil || *carouselStyle == "" {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "icon", creativeID, "style"))
		return false
	}
	return true
}
