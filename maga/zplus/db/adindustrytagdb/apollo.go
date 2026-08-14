package adindustrytagdb

import (
	"context"

	"github.com/chenyanchen/db"
)

const adIndustryTagApolloKey = "IndustryAdvertiseTag"

type adIndustryTagKV struct {
	Apollo db.KV[string, map[int64]string] `inject:""`
}

func NewAdIndustryTagKV(apollo db.KV[string, map[int64]string]) *adIndustryTagKV {
	return &adIndustryTagKV{
		Apollo: apollo,
	}
}

func (a *adIndustryTagKV) Get(ctx context.Context, k int64) (string, error) {
	tags, err := a.Apollo.Get(ctx, adIndustryTagApolloKey)
	if err != nil {
		return "", err
	}
	return tags[k], err
}

func (a *adIndustryTagKV) Set(ctx context.Context, k int64, v string) error {
	panic("implement me")
}

func (a *adIndustryTagKV) Del(ctx context.Context, k int64) error {
	panic("implement me")
}
