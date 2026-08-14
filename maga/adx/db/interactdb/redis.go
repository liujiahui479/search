package interactdb

import (
	"context"
	"errors"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	RDB   redis.Client `inject:"redis"`
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[string, int64](r.Cache, r)
	}
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, key string) (int64, error) {
	clickCnt, err := r.RDB.HGet(ctx, key, "click_cnt").Int64()
	if errors.Is(err, redis.Nil) {
		return clickCnt, nil
	}
	return clickCnt, err
}

func (r *RedisKV) Set(_ context.Context, _ string, _ int64) error {
	return nil
}

func (r *RedisKV) Del(_ context.Context, _ string) error {
	return nil
}
