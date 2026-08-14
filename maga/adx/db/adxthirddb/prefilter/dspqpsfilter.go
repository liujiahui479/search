package filter

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	qpsLimitShard     = 100
	qpsLimitExpire    = 5
	unlimitedQPSLimit = -1
)

func (t *ThirdPreRequestFilter) DspQPSFilter(ctx context.Context, requestContext *model.FrameRequestContext, _ *model.FrameUser, adxDsp *adxdsp.AdxDsp, _ *adxorder.AdxOrder) (filtered bool, reason string) {
	limit := adxDsp.QPSLimit
	if limit == unlimitedQPSLimit {
		return
	}
	if limit == 0 {
		return true, DspQPSFilterBlank
	}

	if limit < qpsLimitShard {
		limit = qpsLimitShard
	}
	shard := rand.Intn(qpsLimitShard)

	key := fmt.Sprintf("qps_limit:%d:dsp_%d:shard_%d", requestContext.GetBizContext().Timestamp.Unix(), adxDsp.ID, shard)
	reqCount, _ := t.AdxClusterRedis.Incr(ctx, key).Result()

	if reqCount == 1 {
		t.AdxClusterRedis.Expire(ctx, key, time.Duration(qpsLimitExpire)*time.Second)
	}
	if reqCount > limit/qpsLimitShard {
		return true, DspQPSFilter
	}
	return
}
