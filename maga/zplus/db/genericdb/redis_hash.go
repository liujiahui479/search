package genericdb

import (
	"context"
	"errors"

	"github.com/go-redis/redis/v8"
)

type marshalFunc[V any] func(V) ([]any, error)

type unmarshalFunc[V any] func(values []any) (V, error)

type redisHashKV[K comparable, V any] struct {
	redis redis.Cmdable

	keyGenFunc keyGenerateFunc[K]
	marshal    marshalFunc[V]
	unmarshal  unmarshalFunc[V]

	fields []string
}

func NewRedisHashKV[K comparable, V any](
	redis redis.Cmdable,
	keyGenFunc keyGenerateFunc[K],
	marshal marshalFunc[V],
	unmarshal unmarshalFunc[V],
	fields ...string,
) (*redisHashKV[K, V], error) {
	if redis == nil {
		return nil, errors.New("redis client is required")
	}
	if keyGenFunc == nil {
		return nil, errors.New("keyGenFunc is required")
	}
	return &redisHashKV[K, V]{
		redis:      redis,
		keyGenFunc: keyGenFunc,
		marshal:    marshal,
		unmarshal:  unmarshal,
		fields:     fields,
	}, nil
}

func (s *redisHashKV[K, V]) Get(ctx context.Context, k K) (V, error) {
	result, err := s.redis.HMGet(ctx, s.keyGenFunc(k), s.fields...).Result()
	if err != nil {
		var v V
		return v, err
	}
	return s.unmarshal(result)
}

func (s *redisHashKV[K, V]) Set(ctx context.Context, k K, v V) error {
	values, err := s.marshal(v)
	if err != nil {
		return err
	}

	if len(s.fields) != len(values) {
		return errors.New("fields and values count not match")
	}

	args := make([]interface{}, 0, len(s.fields)*2) //nolint:mnd // 2 is the count of fields and values
	for i, field := range s.fields {
		args = append(args, field, values[i])
	}
	_, err = s.redis.HSet(ctx, s.keyGenFunc(k), args...).Result()
	return err
}

func (s *redisHashKV[K, V]) Del(ctx context.Context, k K) error {
	_, err := s.redis.Del(ctx, s.keyGenFunc(k)).Result()
	return err
}
