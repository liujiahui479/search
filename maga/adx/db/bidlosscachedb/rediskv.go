package bidlosscachedb

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

type RedisKV struct {
	RDB redis.Client `inject:"rdb"`

	blcZoneGroups *[][]int64
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	if err := apollo.Monitoring("application", "ADX_BID_LOSS_CACHE_ZONE_GROUPS",
		apollo.ParseAsJSON[[][]int64], &r.blcZoneGroups); err != nil {
		log.Errorf(context.Background(), "RedisKV monitoring blcZoneGroups: %v", err)
	}
	return r, nil
}

func (r *RedisKV) BuildCacheKey(reqCtx *model.FrameRequestContext, user *model.FrameUser) CacheKey {
	return buildCacheKey(r.blcZoneGroups, reqCtx, user)
}

func (r *RedisKV) Get(ctx context.Context, key CacheKey) (*CachedItem, error) {
	raw, err := r.RDB.Get(ctx, key.String()).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var item CachedItem
	if err := json.Unmarshal([]byte(raw), &item); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *RedisKV) SetIfHigher(ctx context.Context, key CacheKey, item *CachedItem, ttl time.Duration) (bool, error) {
	cur, err := r.Get(ctx, key)
	if err != nil {
		return false, err
	}
	if cur != nil && cur.BidPrice >= item.BidPrice {
		return false, nil
	}
	data, err := json.Marshal(item)
	if err != nil {
		return false, err
	}
	return true, r.RDB.SetEX(ctx, key.String(), string(data), ttl).Err()
}

func (r *RedisKV) Del(ctx context.Context, key CacheKey) error {
	return r.RDB.Del(ctx, key.String()).Err()
}

func (r *RedisKV) AsyncSetIfHigher(key CacheKey, item *CachedItem, ttl time.Duration) {
	go r.doAsyncSetIfHigher(key, item, ttl)
}

func (r *RedisKV) doAsyncSetIfHigher(key CacheKey, item *CachedItem, ttl time.Duration) {
	ctx := context.Background()
	ok, err := r.SetIfHigher(ctx, key, item, ttl)
	if err != nil {
		log.Errorf(ctx, "bid_loss_cache SetIfHigher err: %v", err)
		statsd.Increment("ad-assigner.bid_loss_cache.write.error")
		return
	}
	if ok {
		statsd.Increment("ad-assigner.bid_loss_cache.write.success")
	}
}

func (r *RedisKV) AsyncDel(key CacheKey) {
	go r.doAsyncDel(key)
}

func (r *RedisKV) doAsyncDel(key CacheKey) {
	ctx := context.Background()
	if err := r.Del(ctx, key); err != nil {
		log.Errorf(ctx, "bid_loss_cache Del err: %v", err)
		statsd.Increment("ad-assigner.bid_loss_cache.del.error")
	}
}
