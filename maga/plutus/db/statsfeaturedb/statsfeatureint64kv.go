package statsfeaturedb

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/feature"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type StatsFeatureInt64KV struct {
	Cache          cache.Cache  `inject:"cache"`
	RedisClient    redis.Client `inject:"Redis"`
	RedisKeyPrefix string       `inject:"redisKeyPrefix"`
}

func (s *StatsFeatureInt64KV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache(s.Cache, s)
	}
	return s, redis.Nil
}

func (s *StatsFeatureInt64KV) redisKey(k int64) string {
	return fmt.Sprintf("%s:%s", s.RedisKeyPrefix, strconv.FormatInt(k, 10))
}

func (s *StatsFeatureInt64KV) redisMsToSec(v interface{}) int64 {
	return cast.ToInt64(v) / 1000
}

func (s *StatsFeatureInt64KV) Get(ctx context.Context, k int64) (*feature.StatsFeature, error) {
	values, err := s.RedisClient.HMGet(ctx, s.redisKey(k), feature.StatsFeatureFields...).Result()
	if err != nil {
		return nil, err
	}
	if len(values) != len(feature.StatsFeatureFields) {
		return nil, fmt.Errorf("statsfeatureint64kv: HMGet values length != %d", len(feature.StatsFeatureFields))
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

func (*StatsFeatureInt64KV) Set(_ context.Context, _ int64, _ *feature.StatsFeature) error {
	panic("not implemented")
}

func (*StatsFeatureInt64KV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}
