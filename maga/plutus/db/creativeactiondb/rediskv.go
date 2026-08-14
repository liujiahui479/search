package creativeactiondb

import (
	"context"
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/redis"
)

const redisKeyFormat = "ad-effect:ad-creative:%s:%d"

type Key struct {
	Date       string
	CreativeID int64
}

type RedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"Redis"`
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{Redis: redis}
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, *model.ActionData](r.Cache, r)
	}
	return r, nil
}

func redisKey(k Key) string {
	return fmt.Sprintf(redisKeyFormat, k.Date, k.CreativeID)
}

func (r *RedisKV) Get(ctx context.Context, k Key) (*model.ActionData, error) {
	ret := &model.ActionData{}
	e := r.Redis.HMGet(ctx, redisKey(k), "views", "clicks").Scan(ret)
	if !errors.Is(e, redis.Nil) {
		return ret, e
	}
	return ret, nil
}

func (r *RedisKV) Set(ctx context.Context, k Key, v *model.ActionData) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, k Key) error {
	panic("implement me")
}
