package filter

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	frequencyUnset int64 = 0
)

func (t *ThirdPreRequestFilter) DspFrequencyFilter(ctx context.Context, requestContext *model.FrameRequestContext, user *model.FrameUser, adxDsp *adxdsp.AdxDsp, _ *adxorder.AdxOrder) (filtered bool, reason string) {
	reqCtx := requestContext.GetBizContext()

	if adxModel.IsLaunchPrefetch(reqCtx.ZoneID, reqCtx.Prefetch) {
		return
	}
	freq := frequencyUnset
	adxAdZone := adxContext.AdxContext(reqCtx.Pandora).AdxAdZone

	if adxAdZone != nil {
		freq = adxAdZone.DspFreqInterval
	}
	if freq == frequencyUnset {
		return
	}
	key := fmt.Sprintf("dspfreq:u%s:z%d:p%d", getUserID(user), reqCtx.ZoneID, adxDsp.ID)

	ret, err := t.AdxClusterRedis.Get(ctx, key).Int()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "get dsp frequency from redis failed, key: %s, err: %v", key, err)
	}
	if ret == 1 {
		return true, DspFrequencyFilter
	}
	return
}

func getUserID(user *model.FrameUser) string {
	userID := ""
	if user.MemberId() > 0 {
		userID = strconv.FormatInt(user.MemberId(), 10)
	} else if user.GetBizUser().UserTrackID != "" {
		userID = user.GetBizUser().UserTrackID
	}
	return userID
}
