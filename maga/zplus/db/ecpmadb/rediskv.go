package ecpmadb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
)

type RedisKV struct {
	Client redis.Client `inject:"redis"`
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func NewRedisKV(client redis.Client) *RedisKV {
	return &RedisKV{Client: client}
}

func (r *RedisKV) Get(ctx context.Context, key struct{}) (float64, error) {
	resp, err := r.Client.Get(ctx, "zp_search_ecpm_a").Result()
	if err != nil {
		return 0, err
	}

	return strconv.ParseFloat(resp, 64)
}

func (r *RedisKV) Set(ctx context.Context, key struct{}, v float64) error {
	return nil
}

func (r *RedisKV) Del(ctx context.Context, key struct{}) error {
	return nil
}
