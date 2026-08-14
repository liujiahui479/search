package skudb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/redis"
)

const skuRedisKeyFormat = "sku:%d:%s"

type RedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"Redis"`
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{Redis: redis}
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, string](r.Cache, r)
	}
	return r, nil
}

func redisKey(skuKey Key) string {
	return fmt.Sprintf(skuRedisKeyFormat, skuKey.CommodityLibrary, skuKey.SkuID)
}

func (r *RedisKV) Get(ctx context.Context, skuKey Key) (string, error) {
	return r.Redis.Get(ctx, redisKey(skuKey)).Result()
}

func (r *RedisKV) Set(ctx context.Context, skuKey Key, skuInfo string) error {
	return nil
}

func (r *RedisKV) Del(ctx context.Context, skuKey Key) error {
	return nil
}
