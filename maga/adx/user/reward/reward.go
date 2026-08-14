package reward

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/panjf2000/ants/v2"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

// @TYPE: user
type Reward struct {
	RewardRedisClient redis.Client `inject:"reward_redis_client"`
}

func (r *Reward) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	if !modelZone.IsRewardZone(zoneID) {
		return nil
	}
	wg := sync.WaitGroup{}
	wg.Add(2)
	_ = ants.Submit(func() {
		defer wg.Done()
		r.rewardDistributionLimit(ctx, requestCtx, user)
	})
	_ = ants.Submit(func() {
		defer wg.Done()
		r.rewardRequestLimit(ctx, requestCtx, user)
	})
	wg.Wait()
	return nil
}

func (r *Reward) rewardDistributionLimit(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) {
	zoneID := requestCtx.GetBizContext().ZoneID
	redisKey := r.rewardDistributionKey(zoneID, user.MemberId(), time.Now())
	if redisKey == "" {
		return
	}
	count, err := r.RewardRedisClient.Get(ctx, redisKey).Int()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, " rewardLimit error key :%s err: %v", redisKey, err)
		return
	}
	adxContext.AdxContext(requestCtx.GetBizContext().Pandora).RewardDistributionCount = int64(count)
}

func (r *Reward) rewardRequestLimit(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) {
	now := time.Now()
	redisKey := fmt.Sprintf("reward_task:request:%d", user.MemberId())

	count, err := r.RewardRedisClient.ZCount(ctx, redisKey, fmt.Sprintf("%d", now.UnixMilli()-60*1000), fmt.Sprintf("%d", now.UnixMilli())).Result()
	adxContext.AdxContext(requestCtx.GetBizContext().Pandora).RewardRequestCount = count
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "rewardRequestLimit zcount error key:%s err:%v", redisKey, err)
		adxContext.AdxContext(requestCtx.GetBizContext().Pandora).RewardRequestCount = -1
		return
	}
	_ = ants.Submit(func() {
		r.RewardRedisClient.ZAdd(ctx, redisKey, &redis.Z{Score: float64(now.UnixMilli()), Member: now.UnixNano()})
		r.RewardRedisClient.Expire(ctx, redisKey, 2*time.Minute)
	})
}

func (r *Reward) rewardDistributionKey(zoneID, memberID int64, now time.Time) string {
	switch zoneID {
	case modelZone.AdZoneAppRewardVideo:
		return fmt.Sprintf("reward:distribution:%d:%d:%s", zoneID, memberID, time.Now().Format("20060102"))
	case modelZone.AdZoneAppRewardWelfare, modelZone.AdZoneAppRewardSelfWelfare:
		return fmt.Sprintf("welfare_reward:distribution:%d:%s", memberID, now.Format("20060102"))
	case modelZone.AdZoneAppRewardTask:
		return fmt.Sprintf("reward_task:distribution:%d:%s", memberID, now.Format("20060102"))
	default:
		return ""
	}
}
