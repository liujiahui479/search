package creativeclickdb

import (
	"context"
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/redis"
)

const creativeClickRedisKeyFormat = "ad-effect:creative-his:%d"

type RedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"Redis"`
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{Redis: redis}
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[int64, int64](r.Cache, r)
	}
	return r, nil
}

func redisKey(cid int64) string {
	return fmt.Sprintf(creativeClickRedisKeyFormat, cid)
}

func (r *RedisKV) Get(ctx context.Context, cid int64) (int64, error) {
	key := redisKey(cid)
	ret, err := r.Redis.HGet(ctx, key, "click_cnt").Int64()
	if !errors.Is(err, redis.Nil) {
		return ret, err
	}
	return 0, nil
}

func (r *RedisKV) Set(ctx context.Context, cid int64, clicks int64) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, cid int64) error {
	panic("implement me")
}
