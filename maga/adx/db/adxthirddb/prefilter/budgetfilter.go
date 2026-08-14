package filter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	dailyLimitUnset int64 = -1
	cpmUnit               = 1000
)

const (
	rtbBudgetPrefixKey = "adx:daily:%s:%d:%s"
)

func (t *ThirdPreRequestFilter) BudgetFilter(ctx context.Context, requestContext *model.FrameRequestContext, _ *model.FrameUser, _ *adxdsp.AdxDsp, adxOrder *adxorder.AdxOrder) (bool, string) {
	var filtered bool
	var reason string
	adxCtx := adxContext.AdxContext(requestContext.GetBizContext().Pandora)
	now := time.Now()
	dailyLimit := dailyLimitUnset
	if adxOrder != nil {
		dailyLimit = adxOrder.GetBudget(adxCtx.FlowType, now)
	}
	if dailyLimit == dailyLimitUnset {
		return filtered, reason
	}
	today := now.Format("20060102")

	budget := dailyLimit * cpmUnit
	if budget <= 0 {
		return true, BudgetFilterNoBudgetToday
	}
	zone := adxCtx.AdxAdZone
	if zone == nil {
		return filtered, reason
	}
	key := fmt.Sprintf(rtbBudgetPrefixKey, today, adxOrder.DealID, adxCtx.FlowType)
	field := "views"
	if zone.IsImpressionBudget() {
		field = "impressions"
	}
	delivered, err := t.DataStatsRedis.HGet(ctx, key, field).Int64()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "GetRTBOrderData error: %d, %s", adxOrder.DealID, err)
		return true, BudgetFilterBudge
	}
	if delivered > budget {
		return true, BudgetFilterBudge
	}
	return filtered, reason
}
