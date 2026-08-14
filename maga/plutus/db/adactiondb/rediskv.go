package adactiondb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
)

const redisKeyFormat = "ad-effect:ad:%s:%d"

type Key struct {
	Date string
	AdID int32
}

type RedisKV struct {
	Redis redis.Client `inject:"Redis"`
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{Redis: redis}
}

func (r *RedisKV) InitKV(c map[string]string) (any, error) {
	return r, nil
}

func redisKey(k Key) string {
	return fmt.Sprintf(redisKeyFormat, k.Date, k.AdID)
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
