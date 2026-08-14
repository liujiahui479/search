package userviewedproductdb

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

type RedisKV struct {
	Rdb redis.Cmdable `inject:"redis"`
}

func (s *RedisKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func (s *RedisKV) Get(ctx context.Context, memberID int64) (map[string]int64, error) {
	result, err := s.Rdb.HGetAll(ctx, redisKey(memberID)).Result()
	if err != nil {
		return nil, err
	}

	viewedProductCount := make(map[string]int64, len(result))
	for productName, viewCountStr := range result {
		viewCount, err := strconv.ParseInt(viewCountStr, 10, 64)
		if err != nil {
			continue
		}
		viewedProductCount[productName] = viewCount
	}
	return viewedProductCount, nil
}

func (s *RedisKV) Set(_ context.Context, _ int64, _ map[string]int64) error {
	panic("implement me")
}

func (s *RedisKV) Del(_ context.Context, _ int64) error {
	panic("implement me")
}

func redisKey(memberID int64) string {
	date := time.Now().Format("20060102")
	return fmt.Sprintf("ad-zp-freq-control-user-product:%s:%d", date, memberID)
}
