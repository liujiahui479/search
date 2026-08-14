package featuresetdb

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/gogo/protobuf/proto"
)

type RedisKV struct {
	Redis redis.Client `inject:"redis"`

	TTL time.Duration `inject:"ttl"`
}

func NewRedisKV(redis redis.Client, ttl time.Duration) *RedisKV {
	return &RedisKV{
		Redis: redis,
		TTL:   ttl,
	}
}

func (s *RedisKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func generateRedisKey(k Key) string {
	id := k.ContentID
	return strings.Join([]string{"log", k.RequestID, id.DocType.String(), strconv.FormatInt(id.Id, 10)}, ":")
}

func (s *RedisKV) Get(ctx context.Context, k Key) (*feature.FeatureSet, error) {
	return nil, errors.New("not implemented")
}

func (s *RedisKV) Set(ctx context.Context, k Key, featureSet *feature.FeatureSet) error {
	data, err := proto.Marshal(featureSet)
	if err != nil {
		return err
	}

	_, err = s.Redis.SetEX(ctx, generateRedisKey(k), data, s.TTL).Result()
	return err
}

func (s *RedisKV) Del(ctx context.Context, k Key) error {
	return errors.New("not implemented")
}
