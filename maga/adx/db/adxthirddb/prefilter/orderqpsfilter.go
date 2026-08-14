package filter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	requestDailyLimitUnset int64 = -1
)

func (t *ThirdPreRequestFilter) OrderQPSFilter(ctx context.Context, requestContext *model.FrameRequestContext, _ *model.FrameUser, _ *adxdsp.AdxDsp, adxOrder *adxorder.AdxOrder) (filtered bool, reason string) {
	limit := requestDailyLimitUnset
	if adxOrder != nil {
		limit = adxOrder.RequestDailyLimit
	}
	if limit == requestDailyLimitUnset {
		return
	}
	if limit == 0 || limit < requestDailyLimitUnset {
		return true, OrderQPSFilter
	}
	key := fmt.Sprintf("adx:request-daily:%s:%d", time.Unix(requestContext.GetBizContext().Timestamp.Unix(), 0).Format("20060102"), adxOrder.DealID)
	count, err := t.AdxClusterRedis.Get(ctx, key).Int64()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "adx-cluster redis GetOrderRequestDaily  error: %v", err)
	}
	if count >= limit*cpmUnit {
		return true, OrderQPSFilter
	}
	return
}
