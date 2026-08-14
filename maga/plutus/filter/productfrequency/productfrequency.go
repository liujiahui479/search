package productfrequency

import (
	"context"
	"fmt"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverfrequencydb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

// @TYPE: filter
type ProductFrequencyFilter struct {
	*filter.TelemetryFilter

	XGConfig                  *xgconfig.XGConfig          `inject:"xg_config"`
	DeliverFreqKV             *deliverfrequencydb.MysqlKV `inject:"deliverFrequencyKV"`
	Max                       int                         `config:"max"`
	Interval                  int                         `config:"interval"`
	carouselSwitch            *int
	taobaoLiveIntervalMinutes *int
}

func (p *ProductFrequencyFilter) InitLogic(name string, config map[string]string) (any, error) {
	p.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	p.TelemetryFilterFunc = p.Filter
	if err := apollo.Monitoring("application", "carousel_switch", apollo.ParseAsInt, &p.carouselSwitch); err != nil {
		return nil, err
	}
	if err := apollo.Monitoring("ssp_config", "taobao_live_interval_minutes", apollo.ParseAsInt, &p.taobaoLiveIntervalMinutes); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *ProductFrequencyFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 || plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FrequencyType != plutusContext.FrequencyTypeFeed {
		return items, nil
	}
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppRewardSelfWelfare {
		return items, nil
	}
	carouselViewFreq := zone.IsCarouselZoneID(requestCtx.GetBizContext().ZoneID)

	if cs := p.carouselSwitch; cs != nil && *cs == 0 {
		carouselViewFreq = false
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if p.check(ctx, requestCtx, item, carouselViewFreq) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (p *ProductFrequencyFilter) check(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, carouselViewFreq bool) bool {
	bizCtx := requestCtx.GetBizContext()
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraCtx := plutusContext.PlutusContext(bizCtx.Pandora)

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid &&
		p.XGConfig.NewInstallRetargetConfig()[pandoraItem.IndexAd.GetProductUUID()] != nil &&
		slices.Contains(pandoraCtx.NewInstallRetargetData.PackageNameList, pandoraItem.CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)) {
		return true
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
		if bizCtx.BundleID == "com.taobao.live" {
			return p.checkTaobaoLiveQuickApp(requestCtx, pandoraItem.IndexAd.GetProductUUID(), requestCtx.GetBizContext().ChannelID)
		}
		return true
	}
	maxCount, interval := p.resolveThreshold(ctx, requestCtx, item)
	return p.checkDeliverx(requestCtx, item, maxCount, interval)
}

func (p *ProductFrequencyFilter) resolveThreshold(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) (int, int) {
	maxCount, interval := p.Max, p.Interval
	productUUID := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
	freqType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FrequencyType
	if st := p.DeliverFreqKV.ProductStrategy(ctx, productUUID, freqType); st != nil {
		if st.Interval > 0 {
			interval = st.Interval
		}
		if st.Times > 0 {
			maxCount = st.Times
		}
	}
	return maxCount, interval
}

func (p *ProductFrequencyFilter) checkTaobaoLiveQuickApp(requestCtx *model.FrameRequestContext, productUUID, channelID int64) bool {
	interval := 12
	if p.taobaoLiveIntervalMinutes != nil {
		interval = *p.taobaoLiveIntervalMinutes
	}
	interval *= 60
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if len(pandoraCtx.PackageProductUIDDeliverX) == 0 {
		return true
	}
	deliverX := pandoraCtx.PackageProductUIDDeliverX[productUUID]
	if len(deliverX) == 0 {
		return true
	}
	if deliverX[len(deliverX)-1]+int64(interval) >= requestCtx.GetBizContext().Timestamp.Unix() {
		statsd.Increment(fmt.Sprintf("plutus-adserver-service.filter.productfrequency.taobaolivequickapp.%d", channelID))
		return false
	}
	return true
}

func (p *ProductFrequencyFilter) checkDeliverx(requestCtx *model.FrameRequestContext, item *model.FrameItem, maxCount int, interval int) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	id := pandoraItem.IndexAd.GetProductUUID()
	deliverx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ProductUIDDeliverX[id]

	if len(deliverx) == 0 {
		return true
	}

	if len(deliverx) >= maxCount {
		return false
	}

	if interval > 0 && deliverx[len(deliverx)-1]+int64(interval) >= requestCtx.GetBizContext().Timestamp.Unix() {
		return false
	}

	return true
}
