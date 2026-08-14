package campaignptrdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
)

const (
	PTRRedisPrex = "ptr:"
)

type RedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"Redis"`
}

func (s *RedisKV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewCache[int64, int64](s.Cache, s)
	}
	return s, nil
}

func (s *RedisKV) Get(ctx context.Context, campaignID int64) (int64, error) {
	value, err := s.Redis.Get(ctx, fmt.Sprint(PTRRedisPrex, cast.ToString(campaignID))).Int64()
	if err != nil && !errors.Is(err, redis.Nil) {
		return value, err
	}
	return value, nil
}

func (s *RedisKV) Set(ctx context.Context, campaignID int64, campaignPTR int64) error {
	panic("not implemented")
}

func (s *RedisKV) Del(ctx context.Context, campaignID int64) error {
	panic("not implemented")
}
