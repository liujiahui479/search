package sensitivecontentdb

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RedisKV struct {
	RDB   redis.Client `inject:"redis"`
	Cache cache.Cache  `inject:"cache"`
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, bool](r.Cache, r)
	}
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, key Key) (bool, error) {
	var redisKey = r.redisKey(key)
	if redisKey == "" {
		return false, fmt.Errorf("invalid key: %v", key)
	}
	result, _ := r.RDB.Get(ctx, redisKey).Int()
	return result == 1, nil
}

func (r *RedisKV) Set(ctx context.Context, key Key, _ bool) error {
	var redisKey = r.redisKey(key)
	if redisKey == "" {
		return fmt.Errorf("invalid key: %v", key)
	}
	err := r.RDB.SetEX(ctx, redisKey, "1", time.Second*24*3600).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisKV) redisKey(key Key) string {
	var redisKey string
	switch key.ContentType {
	case ContentTypeAnswer:
		redisKey = fmt.Sprintf("abd_%d", key.ContentID)
	case ContentTypeQuestion:
		redisKey = fmt.Sprintf("qbd_%d", key.ContentID)
	case ContentTypeArticle:
		redisKey = fmt.Sprintf("arbd_%d", key.ContentID)
	}
	return redisKey
}

func (r *RedisKV) Del(_ context.Context, _ Key) error {
	return nil
}
