package thirds

import (
	"context"
	"fmt"
	"slices"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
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
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	modelThird "git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

const bidLossCacheAbMapKey = "ad_algorithm_member:ve_huancun"

// @TYPE: user
type Thirds struct {
	*user.Logger

	AdxThird        *adxthirddb.AdxThird                                        `inject:"adx_third"`
	ZhiHuTemplateKV db.KV[zhuhutemplatedb.Key, *template.ZhiHuTemplate]         `inject:"zhihu_template_kv"`
	AdxDspKV        db.KV[int64, *adxdsp.AdxDsp]                                `inject:"adx_dsp_kv"`
	AdxOrderKV      db.KV[adxorderdb.Key, []*adxorder.AdxOrder]                 `inject:"adx_order_kv"`
	AdxThirdAdZone  db.KV[adxthirdadzonedb.Key, *adxthirdadzone.AdxThirdAdZone] `inject:"adx_third_ad_zone_kv"`
	AdxBlackUserKV  db.KV[int64, bool]                                          `inject:"adx_black_user_kv"`

	liteDealIDs   *map[int64]bool
	blcExpMinutes *map[string]int64
}

func (t *Thirds) InitLogic(name string, config map[string]string) (any, error) {
	t.Logger = user.NewLogger(name, config)
	t.LogFunc = t.Thirds
	if err := apollo.Monitoring("application", "lite_deal_ids", apollo.ParseAsJSON[map[int64]bool], &t.liteDealIDs); err != nil {
		log.Errorf(context.Background(), "monitoring lite_deal_ids: %s", err)
	}
	if t.AdxThird.CacheKV != nil {
		if err := apollo.Monitoring("application", "ADX_BID_LOSS_CACHE_EXP_CONFIG",
			apollo.ParseAsJSON[map[string]int64], &t.blcExpMinutes); err != nil {
			log.Errorf(context.Background(), "Thirds monitoring blcExpMinutes: %v", err)
		}
	}
	return t, nil
}

func (t *Thirds) Thirds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizContext := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if len(adxCtx.Upstreams) == 0 {
		return nil
	}
	isThird := false
	for _, upstreams := range adxCtx.Upstreams {
		for _, upstream := range upstreams {
			if upstream == adxorder.UpstreamAdxPD {
				isThird = true
				break
			}
		}
	}
	if !isThird {
		return nil
	}

	thirds := t.preThirds(ctx, requestCtx, user, adxCtx.ZhihuAdZone)
	if len(thirds) == 0 {
		return nil
	}
	adxCtx.ThirdRecallers = thirds

	t.appendBidLossCacheRecaller(requestCtx, user, adxCtx)
	return nil
}

func (t *Thirds) appendBidLossCacheRecaller(
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	adxCtx *adxContext.Context,
) {
	if t.AdxThird.CacheKV == nil || t.blcExpMinutes == nil {
		return
	}
	if requestCtx.GetBizContext().Prefetch {
		return
	}
	if adxCtx.IsPreview {
		return
	}
	expGroupID := requestCtx.GetCommonContext().AbMap()[bidLossCacheAbMapKey]
	if (*t.blcExpMinutes)[expGroupID] <= 0 {
		return
	}
	adxCtx.ThirdRecallers = append(adxCtx.ThirdRecallers, &modelThird.ThirdRecaller{
		ThirdInfo: &modelThird.ThirdInfo{},
		Recaller:  t.AdxThird.RecallFromCache,
	})
}

func (t *Thirds) preThirds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, zhihuAdZone *zhihuadzone.ZhiHuAdZone) []*modelThird.ThirdRecaller {
	isLite := requestCtx.GetBizContext().AppType == modelContext.APPTypeLite
	if user.GetBizUser().VIPType != nil && *user.GetBizUser().VIPType == modelUser.VIPTypeSVIP {
		statsd.Increment(fmt.Sprintf("ad-assigner.graph.adx.check.checkPrepare.zone.%d.reason.svip.count", requestCtx.GetBizContext().ZoneID))
		return nil
	}
	if t.closeThirdAd(requestCtx) {
		return nil
	}
	if isBlack, _ := t.AdxBlackUserKV.Get(ctx, user.MemberId()); isBlack {
		statsd.Increment(fmt.Sprintf("ad-assigner.graph.adx.check.checkPrepare.zone.%d.reason.black_member.count", requestCtx.GetBizContext().ZoneID))
		return nil
	}
	modelCtx := requestCtx.GetBizContext()
	pandoraRequestCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	orders, _ := t.AdxOrderKV.Get(ctx, adxorderdb.Key{ZoneID: modelCtx.ZoneID})
	if len(orders) == 0 {
		return nil
	}
	orders = t.targetingFilter(requestCtx, user, orders)
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	belongAdx := t.trafficBelongsToAdx(requestCtx, zhihuAdZone)
	prefetchDspExists := map[int64]bool{}
	thirdRecallers := make([]*modelThird.ThirdRecaller, 0, len(orders))
	for _, order := range orders {

		if isLite && !t.isLiteDeal(order.DealID) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "lite_deal", order.DealID))
			continue
		}

		if requestCtx.GetBizContext().AppType == modelContext.APPTypeZhiHu && t.isLiteDeal(order.DealID) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "zhihu_black_deal", order.DealID))
			continue
		}

		if !belongAdx && order.Priority >= adxorder.PriorityForBrandBoundary {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "strategy", order.DealID))
			continue
		}

		if !order.IsValidSaleType() {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "sale_type", order.DealID))
			continue
		}

		if !order.IsDeliverSSPFlow(adxCtx.ZhihuDealID) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, fmt.Sprintf("%s_%s", pandoraRequestCtx.FlowType, "flow"), order.DealID))
			continue
		}

		if order.GetSaleType() != adxorder.SaleTypeRTB && order.GetPrice() < adxCtx.AdxAdZone.GetBidFloorPrice(modelCtx.PlatformType) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, fmt.Sprintf("%s_%s", pandoraRequestCtx.FlowType, "price"), order.DealID))
			continue
		}

		if requestCtx.GetBizContext().PlatformType == modelContext.PlatformHarmonyApp && order.DspID != adxdsp.DspIDJingDong {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "harmony", order.DealID))
			continue
		}

		if modelCtx.Prefetch && prefetchDspExists[order.DspID] {
			continue
		}

		adxDsp, _ := t.AdxDspKV.Get(ctx, order.DspID)
		if adxDsp == nil {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "dsp", order.DealID))
			continue
		}

		if adxDsp.System == adxdsp.SystemGlory && !t.targetApp(requestCtx.GetBizContext().AppType, order.Extension.TargetApps) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "pd_target_app", order.DealID))
			continue
		}
		if adxDsp.ID == adxdsp.DspIDKuaiShou && requestCtx.GetBizContext().AppType != modelContext.APPTypeZhiHu {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "rtb_target_app", order.DealID))
			continue
		}
		adxThirdAdKey := adxthirdadzonedb.Key{
			DspID:    adxDsp.ID,
			ZoneID:   requestCtx.GetBizContext().ZoneID,
			Platform: requestCtx.GetBizContext().PlatformType,
			Type:     0,
		}
		if order.GetThirdZID() != "" {
			adxThirdAdKey = adxthirdadzonedb.Key{
				ZoneID:   requestCtx.GetBizContext().ZoneID,
				ThZoneID: order.GetThirdZID(),
				Type:     1,
			}
		}

		adxThird, _ := t.AdxThirdAdZone.Get(ctx, adxThirdAdKey)

		orderTemplateName := order.Extension.GetExtensionTemplateName()
		var orderTemplate *template.ZhiHuTemplate
		if orderTemplateName != "" {
			orderTemplate, _ = t.ZhiHuTemplateKV.Get(ctx, zhuhutemplatedb.Key{
				System:       adxDsp.System,
				TemplateName: orderTemplateName,
			})

			style := order.Extension.GetExtensionNewStyle(requestCtx.GetBizContext().Location)
			if style != nil && orderTemplate != nil {
				orderTemplate.NewStyle = *style
			}
		}
		prefetchDspExists[order.DspID] = true
		thirdRecallers = append(thirdRecallers, modelThird.NewThirdRecaller(t.AdxThird.RecallAds, adxDsp, order, adxThird, orderTemplate, nil))
	}
	return thirdRecallers
}

func (t *Thirds) isLiteDeal(dealID int64) bool {
	if t.liteDealIDs == nil || len(*t.liteDealIDs) == 0 {
		return false
	}
	return (*t.liteDealIDs)[dealID]
}

func (t *Thirds) targetApp(appType int, targetApps []string) bool {
	if len(targetApps) == 0 {
		return true
	}
	switch appType {
	case modelContext.APPTypeZhiHu:
		return slices.Contains(targetApps, "zhihu")
	case modelContext.APPTypeLite:
		return slices.Contains(targetApps, "yanxuan")
	case modelContext.APPTypeYanYan:
		return slices.Contains(targetApps, "yanyan")
	default:
		return false
	}
}

func (t *Thirds) trafficBelongsToAdx(requestCtx *model.FrameRequestContext, zhihuAdZone *zhihuadzone.ZhiHuAdZone) bool {

	if zhihuAdZone.Strategy == zhihuadzone.StrategyPlutusOnly {
		return false
	} else if zhihuAdZone.Strategy > 0 {

		if requestCtx.GetBizContext().UserBrushNum >= zhihuAdZone.Strategy {
			return false
		}
	}
	return true
}

func (t *Thirds) closeThirdAd(requestCtx *model.FrameRequestContext) bool {
	if modelZone.IsRewardZone(requestCtx.GetBizContext().ZoneID) {
		return false
	}
	if v := requestCtx.GetBizContext().Headers["x-ad.setting.cad"]; v == "1" {
		statsd.Increment(fmt.Sprintf("ad-assigner.graph.adx.check.checkPrepare.zone.%d.reason.setting_cad.count", requestCtx.GetBizContext().ZoneID))
		return true
	}
	if requestCtx.GetBizContext().IsBaggageFlow {
		return true
	}
	return false
}

func (t *Thirds) targetingFilter(requestCtx *model.FrameRequestContext, user *model.FrameUser, orders []*adxorder.AdxOrder) []*adxorder.AdxOrder {
	if len(orders) == 0 {
		return orders
	}
	modelCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	device := user.GetBizUser().DeviceInfo
	newOrders := make([]*adxorder.AdxOrder, 0, len(orders))
	for _, order := range orders {
		if !order.Targeting.InGeo(modelCtx.CityCode, adxCtx.ProvinceCode) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "geo", order.DealID))
			continue
		}
		if !order.Targeting.InPlatform(modelCtx.PlatformType) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "platform", order.DealID))
			continue
		}
		if !order.Targeting.InBrand(device.Brand) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "brand", order.DealID))
			continue
		}
		if !order.Targeting.InNetwork(device.Network) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "network", order.DealID))
			continue
		}
		if !order.Targeting.InMemberID(user.MemberId()) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdPreCheckMetricsBucket, "memberID", order.DealID))
			continue
		}
		newOrders = append(newOrders, order)
	}
	return newOrders
}
