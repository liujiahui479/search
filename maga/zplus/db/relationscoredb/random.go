package relationscoredb

import (
	"context"
	"math/rand"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type randomKV struct{}

func NewRandomKV() *randomKV {
	return &randomKV{}
}

func (s *randomKV) Get(ctx context.Context, keys []Key) (map[Key]*item.Relation, error) {
	if len(keys) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	result := make(map[Key]*item.Relation, len(keys))

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for idx, key := range keys {
		r.Seed(int64(idx))

		result[key] = &item.Relation{
			RelPredicted:  true,
			RelationScore: r.Float64(),
		}
	}

	return result, nil
}

func (s *randomKV) Set(ctx context.Context, kvs map[Key]*item.Relation) (errs error) {
	return nil
}

func (s *randomKV) Del(ctx context.Context, keys []Key) error { return nil }
