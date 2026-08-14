package zphighvalueyield

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxctx "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

const (
	zpHighValueEnableKey    = "ZP_HIGH_VALUE_ENABLE"
	zpHighValueDspBlacklist = "ZP_HIGH_VALUE_DSP_BLACKLIST"
	abKeyVeBrandHqEx        = "ad_algorithm_member:ve_brand_hq_ex"

	metricPDRequest       = "ad-assigner.zp_high_value.pd.request.zone.%d"
	metricPDFiltered      = "ad-assigner.zp_high_value.pd.filtered.zone.%d.deal.%d"
	metricPDSkipBlacklist = "ad-assigner.zp_high_value.pd.skip.zone.%d.reason.dsp_blacklist"
	metricPDRedisErr      = "ad-assigner.zp_high_value.pd.redis_error.prefix.%s"
)

// @TYPE: filter
type ZpHighValueYield struct {
	ZpHighValueRedis redis.Client `inject:"zp_high_value_redis"`
	dspBlacklist     *[]int64
}

func (z *ZpHighValueYield) Load(ctx context.Context, _ string, _ map[string]string) error {
	if err := apollo.Monitoring("application", zpHighValueDspBlacklist, apollo.ParseAsJSON[[]int64], &z.dspBlacklist); err != nil {
		log.Errorf(ctx, "ZpHighValueYield monitoring %s: %v", zpHighValueDspBlacklist, err)
	}
	return nil
}

func (z *ZpHighValueYield) ProcessFilter(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	modelCtx := reqCtx.GetBizContext()
	adxCtx := adxctx.AdxContext(modelCtx.Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	if modelCtx.Prefetch {
		return items, nil
	}
	if modelCtx.ZoneID != int64(adzone.AdZoneID_ADZONE_APP_FEED) {
		return items, nil
	}
	if !config.GetBool(zpHighValueEnableKey, false) {
		return items, nil
	}
	memberID := user.MemberId()
	if memberID <= 0 {
		return items, nil
	}
	keyPrefix := zpBrandYieldKeyPrefix(reqCtx.GetCommonContext().AbMap())
	if keyPrefix == "" {
		return items, nil
	}
	if z.ZpHighValueRedis == nil {
		return items, nil
	}

	dspBlacklist := z.dspBlacklistIDs()

	yesterday := time.Now().AddDate(0, 0, -1).Format("20060102")
	zoneID := modelCtx.ZoneID

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		it := adxItem.AdxItem(item.GetBizItem().Pandora)
		if it.Reason != adxItem.Ok {
			continue
		}
		if !isBrandPDGlory(it) {
			results = append(results, item)
			continue
		}
		dspID := pdDspID(it)
		if isZpDspBlacklisted(dspID, dspBlacklist) {
			statsd.Increment(fmt.Sprintf(metricPDSkipBlacklist, zoneID))
			results = append(results, item)
			continue
		}
		statsd.Increment(fmt.Sprintf(metricPDRequest, zoneID))
		key := fmt.Sprintf("%s_user:%s:%d", keyPrefix, yesterday, memberID)
		val, err := z.ZpHighValueRedis.Get(ctx, key).Result()
		if errors.Is(err, redis.Nil) {
			results = append(results, item)
			continue
		}
		if err != nil {
			statsd.Increment(fmt.Sprintf(metricPDRedisErr, keyPrefix))
			log.Warnf(ctx, "zp high value pd redis get key %s: %v", key, err)
			results = append(results, item)
			continue
		}
		if val == "" {
			results = append(results, item)
			continue
		}

		it.Reason = adxItem.ThirdZpHighValueYieldPD
		it.ReasonName = "zp_high_value_yield_pd"
		dealID := int64(0)
		if it.AdxOrder != nil {
			dealID = it.AdxOrder.DealID
		}
		statsd.Increment(fmt.Sprintf(metricPDFiltered, zoneID, dealID))
		results = append(results, item)
	}
	return results, nil
}

func (z *ZpHighValueYield) dspBlacklistIDs() []int64 {
	if z.dspBlacklist == nil {
		return nil
	}
	return *z.dspBlacklist
}

func isBrandPDGlory(it *adxItem.Item) bool {
	if it == nil || it.AdxOrder == nil {
		return false
	}
	return it.AdxOrder.IsGloryPD()
}

func pdDspID(it *adxItem.Item) int64 {
	if it.AdxOrder == nil {
		return 0
	}
	return it.AdxOrder.DspID
}

func isZpDspBlacklisted(dspID int64, blacklist []int64) bool {
	if dspID <= 0 || len(blacklist) == 0 {
		return false
	}
	return slices.Contains(blacklist, dspID)
}

func zpBrandYieldKeyPrefix(ab map[string]string) string {
	if ab == nil {
		return ""
	}
	val := ab[abKeyVeBrandHqEx]
	switch val {
	case "1":
		return "zp_highuser_top5_ecpm"
	case "2":
		return "zp_highuser_top10_ecpm"
	case "3":
		return "zp_highuser_top5_pctcvr"
	case "4":
		return "zp_highuser_top10_pctcvr"
	case "5":
		return "zp_highuser_top10_ecpm"
	default:
		return ""
	}
}
