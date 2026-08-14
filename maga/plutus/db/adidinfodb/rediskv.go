package adidinfodb

import (
	"context"
	"errors"

	"golang.org/x/sync/singleflight"

	cache "git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	FieldCO = "cost"
)

type AdidInfoRedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"Redis"`
	sf    singleflight.Group
}

func (r *AdidInfoRedisKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[string, map[string]string](r.Cache, r)
	}
	return r, nil
}

func (r *AdidInfoRedisKV) Get(ctx context.Context, redisKey string) (map[string]string, error) {
	v, err, _ := r.sf.Do(redisKey, func() (interface{}, error) {
		return r.getFromRedis(ctx, redisKey)
	})
	if err != nil || v == nil {
		return nil, err
	}
	return v.(map[string]string), nil
}

func (r *AdidInfoRedisKV) getFromRedis(ctx context.Context, redisKey string) (map[string]string, error) {
	iter := r.Redis.HScan(ctx, redisKey, 0, "", 200).Iterator()
	res := make(map[string]string, 16)
	for iter.Next(ctx) {
		field := iter.Val()
		if !iter.Next(ctx) {
			log.Errorf(ctx, "adidinfodb: hscan key=%s missing value for field=%s", redisKey, field)
			break
		}
		res[field] = iter.Val()
	}

	if err := iter.Err(); err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	if len(res) == 0 {
		return nil, nil
	}
	return res, nil
}

func (r *AdidInfoRedisKV) Set(ctx context.Context, redisKey string, v map[string]string) error {
	return nil
}

func (r *AdidInfoRedisKV) Del(ctx context.Context, redisKey string) error {
	return nil
}
