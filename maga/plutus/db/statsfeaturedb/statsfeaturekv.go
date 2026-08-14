package statsfeaturedb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/feature"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type StatsFeatureKV struct {
	Cache          cache.Cache  `inject:"cache"`
	RedisClient    redis.Client `inject:"Redis"`
	RedisKeyPrefix string       `inject:"redisKeyPrefix"`
}

func (s *StatsFeatureKV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache(s.Cache, s)
	}
	return s, redis.Nil
}

func (s *StatsFeatureKV) getKey(k string) string {
	return fmt.Sprintf("%s:%s", s.RedisKeyPrefix, k)
}

func (s *StatsFeatureKV) redisMsToSec(v interface{}) int64 {
	return cast.ToInt64(v) / 1000
}

func (s *StatsFeatureKV) Get(ctx context.Context, k string) (*feature.StatsFeature, error) {
	values, err := s.RedisClient.HMGet(ctx, s.getKey(k), feature.StatsFeatureFields...).Result()
	if err != nil {
		return nil, err
	}
	if len(values) != len(feature.StatsFeatureFields) {
		return nil, fmt.Errorf("statsfeaturekv: HMGet values length != %d", len(feature.StatsFeatureFields))
	}
	return &feature.StatsFeature{
		View:                            cast.ToInt64(values[0]),
		Click:                           cast.ToInt64(values[1]),
		QuickArouseRequest:              cast.ToInt64(values[2]),
		QuickArouseSuccess:              cast.ToInt64(values[3]),
		LastViewTimeStamp:               s.redisMsToSec(values[4]),
		LastClickTimeStamp:              s.redisMsToSec(values[5]),
		LastQuickArouseRequestTimeStamp: s.redisMsToSec(values[6]),
		LastQuickArouseSuccessTimeStamp: s.redisMsToSec(values[7]),
	}, nil
}

func (s *StatsFeatureKV) Set(ctx context.Context, key string, value *feature.StatsFeature) error {
	panic("not implemented")
}

func (s *StatsFeatureKV) Del(ctx context.Context, key string) error {
	panic("not implemented")
}
