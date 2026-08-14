package genericdb

import (
	"context"
	"errors"

	"git.in.zhihu.com/go/base/redis"
)

type redisStringKV[K comparable, V any] struct {
	redis redis.Client

	keyGenFunc keyGenerateFunc[K]

	parseFunc parseFunc[V]
}

func NewRedisStringKV[K comparable, V any](
	redis redis.Client,
	keyGenFunc keyGenerateFunc[K],
	parseFunc parseFunc[V],
) (*redisStringKV[K, V], error) {
	if redis == nil {
		return nil, errors.New("redis client is required")
	}
	if keyGenFunc == nil {
		return nil, errors.New("keyGenFunc is required")
	}
	if parseFunc == nil {
		return nil, errors.New("unmarshalFunc is required")
	}
	return &redisStringKV[K, V]{
		redis:      redis,
		keyGenFunc: keyGenFunc,
		parseFunc:  parseFunc,
	}, nil
}

func (s *redisStringKV[K, V]) Get(ctx context.Context, k K) (V, error) {
	data, err := s.redis.Get(ctx, s.keyGenFunc(k)).Bytes()
	if err != nil {
		var v V
		return v, err
	}
	return s.parseFunc(data)
}

func (s *redisStringKV[K, V]) Set(ctx context.Context, k K, v V) error {
	_, err := s.redis.Set(ctx, s.keyGenFunc(k), v, 0).Result()
	return err
}

func (s *redisStringKV[K, V]) Del(ctx context.Context, k K) error {
	_, err := s.redis.Del(ctx, s.keyGenFunc(k)).Result()
	return err
}
