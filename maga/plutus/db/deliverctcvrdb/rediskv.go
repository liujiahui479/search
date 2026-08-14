package deliverctcvrdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

const redisKeyFormat = "ad-effect:ad-product-uuid:5311:%d"

type RedisKV struct {
	CacheConf cache.Cache `inject:"cache"`

	Redis redis.Client `inject:"Redis"`
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	if r.CacheConf.Capacity > 0 {
		return cache.NewCache[int64, *Five311Result](r.CacheConf, r)
	}
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, k int64) (*Five311Result, error) {
	ret := &Five311Result{}

	key := fmt.Sprintf(redisKeyFormat, k)
	err := r.Redis.HMGet(ctx, key, "per_20", "per_30", "per_40").Scan(ret)
	if err != nil {
		return nil, err
	}
	return ret, nil
}

func (r *RedisKV) Set(ctx context.Context, k int64, v *Five311Result) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, k int64) error {
	panic("implement me")
}
