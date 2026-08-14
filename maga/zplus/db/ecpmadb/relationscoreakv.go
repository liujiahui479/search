package ecpmadb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
)

type RelationScoreAKV struct {
	Client redis.Client `inject:"redis"`
}

func (r *RelationScoreAKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func NewRelationScoreAKV(client redis.Client) *RelationScoreAKV {
	return &RelationScoreAKV{Client: client}
}

func (r *RelationScoreAKV) Get(ctx context.Context, key struct{}) (float64, error) {
	resp, err := r.Client.Get(ctx, "zp_search_ecpm_realscore_a").Result()
	if err != nil {
		return 0, err
	}

	return strconv.ParseFloat(resp, 64)
}

func (r *RelationScoreAKV) Set(ctx context.Context, key struct{}, v float64) error {
	return nil
}

func (r *RelationScoreAKV) Del(ctx context.Context, key struct{}) error {
	return nil
}
