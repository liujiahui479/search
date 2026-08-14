package skucategorydb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/redis"
)

const skuCategoryRedisKeyFormat = "sku_category:%d:%d"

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

func redisKey(key Key) string {
	return fmt.Sprintf(skuCategoryRedisKeyFormat, key.CommodityLibrary, key.CategoryID)
}

func (r *RedisKV) Get(ctx context.Context, key Key) (string, error) {
	return r.Redis.SRandMember(ctx, redisKey(key)).Result()
}

func (r *RedisKV) Set(ctx context.Context, key Key, skuID string) error {
	return nil
}

func (r *RedisKV) Del(ctx context.Context, key Key) error {
	return nil
}
