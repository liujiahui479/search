package ocpcbfdb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/cafe/config"
)

type ApolloKV struct {
	Key string `inject:"apolloKey"`
}

func NewApolloKV(key string) *ApolloKV {
	return &ApolloKV{Key: key}
}

func (r *ApolloKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func (r *ApolloKV) Get(ctx context.Context, k int64) (float64, error) {
	getString := config.GetString(r.Key, "1.0")
	float, err := strconv.ParseFloat(getString, 64)
	if err != nil {
		return 1.0, err
	}
	return float, nil
}

func (r *ApolloKV) Set(ctx context.Context, k int64, v float64) error {

	panic("implement me")
}

func (r *ApolloKV) Del(ctx context.Context, k int64) error {

	panic("implement me")
}
