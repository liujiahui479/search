package zoneactiondb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
)

const redisKeyFormat = "ad-effect:zone:%s:%d"

type Key struct {
	Date   string
	ZoneID int64
}

type RedisKV struct {
	Redis redis.Client `inject:"Redis"`

	Cache cache.Cache `inject:"cache"`
}

func (r *RedisKV) InitKV(c map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, *model.ActionData](r.Cache, r)
	}
	return r, nil
}

func redisKey(k Key) string {
	return fmt.Sprintf(redisKeyFormat, k.Date, k.ZoneID)
}

func (r *RedisKV) Get(ctx context.Context, k Key) (*model.ActionData, error) {
	ret := &model.ActionData{}

	key := redisKey(k)
	e := r.Redis.HMGet(ctx, key, "views", "clicks").Scan(ret)
	if e != nil {
		return nil, e
	}

	return ret, nil
}

func (r *RedisKV) Set(ctx context.Context, k Key, v *model.ActionData) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, k Key) error {
	panic("implement me")
}
