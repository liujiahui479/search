package zplussearchitemdb

import (
	"context"
	"errors"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	feature "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/chenyanchen/db"
	"github.com/gogo/protobuf/proto"
)

type redisKV struct {
	redis redis.Client
}

func NewRedisKV(redis redis.Client) *redisKV {
	return &redisKV{
		redis: redis,
	}
}

func (s *redisKV) Get(ctx context.Context, k model.FrameUniqueID) (*feature.ZplusSearchItem, error) {
	bytes, err := s.redis.Get(ctx, redisKey(k)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, db.ErrNotFound
		}
		return nil, fmt.Errorf("redis get: %w", err)
	}

	var item feature.ZplusSearchItem
	if err := proto.Unmarshal(bytes, &item); err != nil {
		return nil, fmt.Errorf("proto unmarshal: %w", err)
	}

	return &item, nil
}

func (s *redisKV) Set(ctx context.Context, k model.FrameUniqueID, v *feature.ZplusSearchItem) error {
	return nil
}

func (s *redisKV) Del(ctx context.Context, k model.FrameUniqueID) error {
	return nil
}
