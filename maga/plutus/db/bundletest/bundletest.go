package bundletest

import (
	"context"
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type BundleTestKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"Redis"`
}

func (bt *BundleTestKV) InitKV(config map[string]string) (any, error) {
	if bt.Cache.Capacity > 0 {
		return cache.NewCache(bt.Cache, bt)
	}
	return bt, nil
}

func (bt *BundleTestKV) Get(ctx context.Context, key Key) ([]string, error) {
	redisKey := bt.redisKey(key)
	values, e := bt.Redis.HKeys(ctx, redisKey).Result()
	if e != nil && !errors.Is(e, redis.Nil) {
		log.Errorf(ctx, "bundle rest hkeys error:%s key:%s", e.Error(), redisKey)
		return nil, e
	}
	return values, nil
}

func (bt *BundleTestKV) redisKey(key Key) string {
	return fmt.Sprintf("user_channel_testing_pos:%d:%d:%s", key.UserID, key.ChannelID, key.Pos)
}

func (bt *BundleTestKV) Set(ctx context.Context, id Key, value []string) error {
	panic("not implemented")
}

func (bt *BundleTestKV) Del(ctx context.Context, id Key) error {
	panic("not implemented")
}
