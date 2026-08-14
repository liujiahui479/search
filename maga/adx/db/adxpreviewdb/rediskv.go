package adxpreviewdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/coocood/freecache"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

const (
	redisExpired = 7 * 24 * 3600
	cacheExpired = 10 * 60
)

type RedisDB struct {
	RDB   redis.Client `inject:"redis"`
	cache *freecache.Cache
}

func (r *RedisDB) InitKV(_ map[string]string) (any, error) {
	r.cache = freecache.NewCache(1024 * 10 * 16)
	return r, nil
}

func (r *RedisDB) GetPreviewResponse(ctx context.Context, key string) string {
	ret, err := r.RDB.Get(ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "adx-cluster redis GetCachePreviewThirdHTTPResponse error: %v", err)
	}
	return ret
}

func (r *RedisDB) SetPreviewResponse(ctx context.Context, key, body string) {
	if _, err := r.cache.Get([]byte(key)); err == nil {
		return
	}
	err := r.RDB.SetEX(ctx, key, body, time.Duration(redisExpired)*time.Second).Err()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "adx-cluster redis SetCachePreviewThirdHTTPResponse error: %v", err)
	}
	_ = r.cache.Set([]byte(key), byteconv.IntToBytes(1), cacheExpired)

}
func (r *RedisDB) GetPreviewThirdCount(ctx context.Context, key string) (int64, error) {
	keyCnt, err := r.RDB.HLen(ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return 0, fmt.Errorf("adx-cluster redis GetPreviewThirdCount error: %v", err)
	}
	return keyCnt, nil
}

func (r *RedisDB) SetPreviewThirdKeywords(ctx context.Context, key, creativeID, keyword string) {
	cacheHashKey := fmt.Sprintf("%s%s", key, creativeID)
	if _, err := r.cache.Get([]byte(cacheHashKey)); err == nil {
		return
	}
	err := r.RDB.Expire(ctx, key, time.Duration(redisExpired)*time.Second).Err()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "adx-cluster redis SetCachePreviewThirdKeywords error: %v", err)
	}
	err = r.RDB.HSet(ctx, key, creativeID, keyword).Err()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "adx-cluster redis SetCachePreviewThirdKeywords error: %v", err)
	}
	_ = r.cache.Set([]byte(cacheHashKey), byteconv.IntToBytes(1), cacheExpired)
}
