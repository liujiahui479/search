package userdatadb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/maypok86/otter/v2"
	"github.com/spf13/cast"
	"golang.org/x/sync/singleflight"
)

const adRedisKeyFormat = "ad-effect:ad:%s:%d"

type adCacheKey struct {
	AdID int64
	Conv string
}

type AdRedisKV struct {
	Redis     redis.Client `inject:"redis"`
	CacheConf cache.Cache  `inject:"cache"`

	cache *otter.Cache[adCacheKey, *UserData]
	sf    singleflight.Group
}

func (a *AdRedisKV) InitKV(_ map[string]string) (any, error) {
	opt := &otter.Options[adCacheKey, *UserData]{
		MaximumSize:      a.CacheConf.Capacity,
		ExpiryCalculator: otter.ExpiryWriting[adCacheKey, *UserData](time.Duration(a.CacheConf.TTL) * time.Second),
		InitialCapacity:  5000,
	}
	c, err := otter.New(opt)
	if err != nil {
		return nil, err
	}
	a.cache = c
	return a, nil
}

func (a *AdRedisKV) Get(ctx context.Context, adID int64, conv string) *UserData {
	if conv == "" {
		conv = "install"
	}
	ck := adCacheKey{AdID: adID, Conv: conv}
	if v, ok := a.cache.GetIfPresent(ck); ok {
		return v
	}
	go a.fetchAndCache(adID, conv)
	return nil
}

func (a *AdRedisKV) fetchAndCache(adID int64, conv string) {
	ctx := context.Background()
	sfKey := fmt.Sprintf("%d:%s", adID, conv)
	a.sf.Do(sfKey, func() (any, error) {
		data, err := a.getFromRedis(ctx, adID, conv)
		if err != nil {
			log.Errorf(ctx, "userdatadb: ad[%d] conv[%s] fetch from redis error: %s", adID, conv, err.Error())
			return nil, err
		}
		a.cache.Set(adCacheKey{AdID: adID, Conv: conv}, data)
		return nil, nil
	})
}

func (a *AdRedisKV) getFromRedis(ctx context.Context, adID int64, conv string) (*UserData, error) {
	fields := []string{"view", "click", "cost", conv, "5311_view", "5208_view", "5209_view", "cpa_view"}

	result, err := a.Redis.HMGet(ctx, a.redisKey(adID), fields...).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}
	if len(result) != len(fields) {
		return nil, fmt.Errorf("userdatadb: ad[%d] hmget result length mismatch", adID)
	}
	ud := &UserData{
		View:     cast.ToFloat64(result[0]),
		Click:    cast.ToFloat64(result[1]),
		Cost:     cast.ToFloat64(result[2]),
		Install:  cast.ToFloat64(result[3]),
		View5311: cast.ToFloat64(result[4]),
		View5208: cast.ToFloat64(result[5]),
		View5209: cast.ToFloat64(result[6]),
		ViewCPA:  cast.ToFloat64(result[7]),
	}
	return ud, nil
}

func (a *AdRedisKV) redisKey(adID int64) string {
	return fmt.Sprintf(adRedisKeyFormat, time.Now().Format("20060102"), adID)
}
