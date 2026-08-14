package deliverproductactiondb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

const redisKeyFormat = "ad-effect:freq-control-product:%s:%d"

type Key struct {
	Date        time.Time
	ProductUUID int64
}

type RedisKV struct {
	Redis     redis.Client `inject:"Redis"`
	CacheConf cache.Cache  `inject:"cache"`

	OtterCache *cache.CacheComponent[string, *DeliverActionData]
}

func (r *RedisKV) InitKV(c map[string]string) (any, error) {
	var err error
	if r.CacheConf.Capacity <= 0 {
		return nil, errors.New("cache capacity must be 0")
	}

	r.OtterCache, err = cache.NewGenericCache[string, *DeliverActionData](r.CacheConf, "deliver_view", r.getProductActionData)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func redisKey(k Key) string {
	return fmt.Sprintf(redisKeyFormat, k.Date.Format("20060102"), k.ProductUUID)
}

func (r *RedisKV) Get(ctx context.Context, k Key) (*DeliverActionData, error) {
	return r.OtterCache.Get(ctx, redisKey(k))
}

func (r *RedisKV) Set(ctx context.Context, k Key, v *DeliverActionData) error {
	r.OtterCache.Set(redisKey(k), v)
	return nil
}

func (r *RedisKV) Del(ctx context.Context, k Key) error {
	panic("implement me")
}

func (r *RedisKV) getProductActionData(ctx context.Context, key string) (*DeliverActionData, error) {
	ret := &DeliverActionData{}
	e := r.Redis.HMGet(ctx, key, "view", "click", "cost").Scan(ret)
	if e != nil {
		return nil, e
	}
	return ret, nil
}
