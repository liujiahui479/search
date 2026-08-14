package bidcarousel

import (
	"context"
	"fmt"
	"sort"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	metricCarousel   = "plutus-adserver-tower.%s.zone.%d.reason.%s.count"
	metricAdCarousel = "plutus-adserver-tower.%s.creative.%d.reason.%s.count"
)

const (
	minCarouselCount = 2
	maxCarouselCount = 3
)

// @TYPE: filter
type BidCarousel struct {
	*filter.TelemetryFilter

	Ray            *tokendb.MysqlKV `inject:"tokenKV"`
	carouselSwitch *int
}

func (b *BidCarousel) InitLogic(name string, config map[string]string) (any, error) {
	b.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	b.TelemetryFilterFunc = b.Carousel
	if err := apollo.Monitoring("application", "carousel_switch", apollo.ParseAsInt, &b.carouselSwitch); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *BidCarousel) Carousel(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	if cs := b.carouselSwitch; cs != nil && *cs == 0 {
		return items, nil
	}
	if b.canIconCarousel(requestCtx, len(items)) {
		var isCarousel bool
		items, isCarousel = b.consolidateIconAds(requestCtx, items)
		b.statsd(items, isCarousel, requestCtx.GetBizContext().ZoneID, "icon")
		return items, nil
	}
	if b.isTruncateCarousel(requestCtx, len(items)) {
		var isCarousel bool
		items, isCarousel = b.consolidateAds(requestCtx, items)
		b.statsd(items, isCarousel, requestCtx.GetBizContext().ZoneID, "carousel")
	}
	return items, nil
}

func (b *BidCarousel) statsd(items []*model.FrameItem, isCarousel bool, zoneID int64, carouselType string) {
	if !isCarousel {
		statsd.Increment(fmt.Sprintf(metricCarousel, carouselType, zoneID, "no_match"))
		return
	}
	pandoraItem := plutusItem.PlutusItem(items[0].GetBizItem().Pandora)
	if len(pandoraItem.CarouselItems) == 0 {
		statsd.Increment(fmt.Sprintf(metricCarousel, carouselType, zoneID, "first"))
	} else {
		statsd.Increment(fmt.Sprintf(metricCarousel, carouselType, zoneID, "success"))
	}
}

func (b *BidCarousel) isTruncateCarousel(requestCtx *model.FrameRequestContext, itemCount int) bool {
	zoneID := requestCtx.GetBizContext().ZoneID
	if !zone.IsCarouselZoneID(zoneID) {
		return false
	}

	if itemCount < 3 {
		statsd.Increment(fmt.Sprintf(metricCarousel, "carousel", zoneID, "adcount"))
		return false
	}

	if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.48.1") {
		return false
	}

	if zoneID == modelZone.AdZoneAppAnswerNewBig || zoneID == modelZone.AdZoneArticleBottom {
		if requestCtx.GetBizContext().Headers["ad_native_type"] != "1" {
			statsd.Increment(fmt.Sprintf(metricCarousel, "carousel", zoneID, "native"))
			return false
		}
	}

	return true
}

func (b *BidCarousel) consolidateAds(requestCtx *model.FrameRequestContext, items []*model.FrameItem) ([]*model.FrameItem, bool) {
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

		if isCarousel || !b.isCarousel(adItem, zoneID) {
			result = append(result, adItem)
			continue
		}

		carouselItems := b.getCarouselModelItems(items, i+1, usedCreativeIDs, zoneID, pandoraItem.IndexAd.GetProductUUID())
		if len(carouselItems) >= minCarouselCount {
			b.buildCarouselModelItems(requestCtx, adItem, carouselItems)
			isCarousel = true
		}
		result = append(result, adItem)
	}
	b.sortByEcpm(result)
	return result, isCarousel
}

func (b *BidCarousel) buildCarouselModelItems(requestCtx *model.FrameRequestContext, adItem *model.FrameItem, carouselItems []*model.FrameItem) {
	pandoraItem := plutusItem.PlutusItem(adItem.GetBizItem().Pandora)
	pandoraItem.CarouselID = requestCtx.GetBizContext().PVID
	pandoraItem.CarouselEcpmScore = pandoraItem.EcpmScore
	pandoraItem.CarouselItems = carouselItems
	pandoraItem.CreativeInfo.CarouselType = typeconv.ToPointer(b.getCarouselType(adItem, carouselItems))
	for _, carouselItem := range carouselItems {
		carouselItemPandora := plutusItem.PlutusItem(carouselItem.GetBizItem().Pandora)
		carouselItemPandora.IsCarousel = true
		carouselItemPandora.CarouselID = pandoraItem.CarouselID
		carouselItemPandora.CreativeInfo.CarouselType = pandoraItem.CreativeInfo.CarouselType
		pandoraItem.CarouselEcpmScore += carouselItemPandora.EcpmScore
	}
}

func (b *BidCarousel) getCarouselModelItems(items []*model.FrameItem, startIndex int, usedCreativeIDs map[int64]bool, zoneID, parentProductUUID int64) []*model.FrameItem {
	carouselCount := maxCarouselCount
	carousels := make([]*model.FrameItem, 0, carouselCount)
	tmpUsedProductUUIDs := make(map[int64]bool, carouselCount)
	for i := startIndex; i < len(items) && len(carousels) < carouselCount; i++ {
		adItem := items[i]
		pandoraItem := plutusItem.PlutusItem(adItem.GetBizItem().Pandora)
		productUUID := pandoraItem.IndexAd.GetProductUUID()

		if parentProductUUID == productUUID || tmpUsedProductUUIDs[productUUID] || usedCreativeIDs[adItem.GetBizItem().CreativeID] {
			continue
		}
		if !b.isCarousel(adItem, zoneID) {
			continue
		}
		tmpUsedProductUUIDs[productUUID] = true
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

func (b *BidCarousel) isCarousel(item *model.FrameItem, zoneID int64) bool {
	bidType := item.GetBizItem().BidType
	creativeID := item.GetBizItem().CreativeID
	if bidType != plutusModel.BidTypeCPM && bidType != plutusModel.BidTypeOCPM {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "bid_type"))
		return false
	}

	if b.Ray.EcpmLimit(item.GetBizItem().UserID) {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "ray"))
		return false
	}

	creative := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	templateName := creative.IndexCreative.GetNewTemplateName_()
	if templateName != creativedb.TemplateVideoPlutus && templateName != creativedb.TemplateBigImage {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "template"))
		return false
	}
	if creative.CreativeInfo.NewAssetStruct == nil {
		return false
	}
	if len(creative.CreativeInfo.NewAssetStruct.GetVerticalImg()) == 0 {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "vertical_img"))
		return false
	}
	if creative.CreativeInfo.Style == nil {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "style_nil"))
		return false
	}
	if carouselStyle := creative.CreativeInfo.Style.GetCarouselStyle(zoneID); carouselStyle == nil || *carouselStyle == "" {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "style"))
		return false
	}
	if creative.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
		statsd.Increment(fmt.Sprintf(metricAdCarousel, "carousel", creativeID, "target_type_kuai_app"))
		return false
	}
	return true
}

func (b *BidCarousel) getCarouselType(item *model.FrameItem, carouselItems []*model.FrameItem) string {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative.GetNewTemplateName_() == creativedb.TemplateBigImage {
		return "广告"
	}
	for _, carouselItem := range carouselItems {
		if plutusItem.PlutusItem(carouselItem.GetBizItem().Pandora).IndexCreative.GetNewTemplateName_() == creativedb.TemplateBigImage {
			return "广告"
		}
	}
	return "视频广告"
}

func (b *BidCarousel) sortByEcpm(items []*model.FrameItem) {
	sort.Slice(items, func(i, j int) bool {
		pandoraItemI := plutusItem.PlutusItem(items[i].GetBizItem().Pandora)
		pandoraItemJ := plutusItem.PlutusItem(items[j].GetBizItem().Pandora)
		iEcpmScore := pandoraItemI.EcpmScore
		if pandoraItemI.CarouselEcpmScore > 0 {
			iEcpmScore = pandoraItemI.CarouselEcpmScore
		}
		jEcpmScore := pandoraItemJ.EcpmScore
		if pandoraItemJ.CarouselEcpmScore > 0 {
			jEcpmScore = pandoraItemJ.CarouselEcpmScore
		}
		return iEcpmScore > jEcpmScore
	})
}
