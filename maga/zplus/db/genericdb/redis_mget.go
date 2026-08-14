package genericdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

type redisMGet[K comparable, V any] struct {
	rdb        redis.Client
	keyGenFunc keyGenerateFunc[K]
	parseFunc  parseFunc[V]
}

func NewRedisMGet[K comparable, V any](
	rdb redis.Client,
	keyGenFunc keyGenerateFunc[K],
	parseFunc parseFunc[V],
) (*redisMGet[K, V], error) {
	if rdb == nil {
		return nil, fmt.Errorf("redis client is required")
	}
	if keyGenFunc == nil {
		return nil, fmt.Errorf("keyGenerateFunc is required")
	}
	if parseFunc == nil {
		return nil, fmt.Errorf("parseFunc is required")
	}
	return &redisMGet[K, V]{
		rdb:        rdb,
		keyGenFunc: keyGenFunc,
		parseFunc:  parseFunc,
	}, nil
}

func (s *redisMGet[K, V]) Get(ctx context.Context, keys []K) (map[K]V, error) {
	if len(keys) == 0 {
		return make(map[K]V), nil
	}

	redisKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		redisKeys = append(redisKeys, s.keyGenFunc(k))
	}

	values, err := s.rdb.MGet(ctx, redisKeys...).Result()
	if err != nil {
		return nil, fmt.Errorf("redis mget: %w", err)
	}

	kvs := make(map[K]V, len(keys))
	for i, v := range values {
		switch instance := v.(type) {
		case nil:
			continue
		case string:
			kvs[keys[i]], err = s.parseFunc(byteconv.StringToBytes(instance))
			if err != nil {
				return nil, fmt.Errorf("parse value: %w", err)
			}
		}
	}

	return kvs, nil
}

func (s *redisMGet[K, V]) Set(ctx context.Context, kvs map[K]V) error {
	if len(kvs) == 0 {
		return nil
	}

	redisKvs := make([]interface{}, 0, len(kvs)*2) //nolint:mnd // 2 is the number of elements in a key-value pair
	for k, v := range kvs {
		redisKvs = append(redisKvs, s.keyGenFunc(k), v)
	}
	_, err := s.rdb.MSet(ctx, redisKvs...).Result()
	return err
}

func (s *redisMGet[K, V]) Del(ctx context.Context, keys []K) error {

	redisKeys := make([]string, 0, len(keys))
	for _, k := range keys {
		redisKeys = append(redisKeys, s.keyGenFunc(k))
	}
	_, err := s.rdb.Del(ctx, redisKeys...).Result()
	return err
}
