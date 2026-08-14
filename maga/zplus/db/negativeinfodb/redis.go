package negativeinfodb

import (
	"context"
	"strings"

	"github.com/go-redis/redis/v8"
)

type RedisKV struct {
	Rdb redis.Cmdable `inject:"redis"`
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, key string) (string, error) {
	values, err := r.Rdb.SMembers(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return strings.Join(values, "@@"), nil
}

func (r *RedisKV) Set(_ context.Context, _ string, _ string) error {
	panic("implement me")
}

func (r *RedisKV) Del(_ context.Context, _ string) error {
	panic("implement me")
}
