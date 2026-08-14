package deliverxdb

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
)

type RedisKV struct {
	Redis redis.Client `inject:"redis"`
}

func (s *RedisKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{Redis: redis}
}

func redisKey(k Key) string {
	return strings.Join([]string{"search:deliverx", k.ZaRequestID, strconv.FormatInt(k.MemberID, 10)}, ":")
}

func (s *RedisKV) Get(ctx context.Context, k Key) ([]string, error) {
	return s.Redis.SMembers(ctx, redisKey(k)).Result()
}

func (s *RedisKV) Set(ctx context.Context, k Key, v []string) error {
	return nil
}

func (s *RedisKV) Del(ctx context.Context, k Key) error {
	return nil
}
