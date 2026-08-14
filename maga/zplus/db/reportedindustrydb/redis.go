package reportedindustrydb

import (
	"context"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisKV struct {
	Rdb redis.Cmdable `inject:"redis"`
}

func NewRedisKV(rdb redis.Cmdable) *RedisKV {
	return &RedisKV{
		Rdb: rdb,
	}
}

func (s *RedisKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func redisKey(memberID int64) string {
	return "reportv2:idi:" + strconv.FormatInt(memberID, 10)
}

func (s *RedisKV) Get(ctx context.Context, memberID int64) ([]int64, error) {
	now := time.Now()
	thirtyDaysAgo := now.AddDate(0, 0, -30)

	result, err := s.Rdb.ZRangeByScore(ctx, redisKey(memberID), &redis.ZRangeBy{
		Min: strconv.FormatInt(thirtyDaysAgo.Unix(), 10),
		Max: strconv.FormatInt(now.Unix(), 10),
	}).Result()
	if err != nil {
		return nil, err
	}

	industries := make([]int64, len(result))
	for i, v := range result {
		industries[i], err = strconv.ParseInt(v, 10, 64)
		if err != nil {
			return nil, err
		}
	}

	return industries, nil
}

func (s *RedisKV) Set(ctx context.Context, memberID int64, industries []int64) error {

	panic("implement me")
}

func (s *RedisKV) Del(ctx context.Context, memberID int64) error {

	panic("implement me")
}
