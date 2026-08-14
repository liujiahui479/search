package advertiserdb

import (
	"context"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
)

type ClickedAdvertiserKV struct {
	Redis redis.Client `inject:"redis"`
}

func (s *ClickedAdvertiserKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func (s *ClickedAdvertiserKV) redisKey(memberID int64) string {
	return strings.Join([]string{"pc", strconv.FormatInt(memberID, 10)}, ":")
}

func NewClickedAdvertiserKV(redis redis.Client) *ClickedAdvertiserKV {
	return &ClickedAdvertiserKV{Redis: redis}
}

func (s *ClickedAdvertiserKV) Get(ctx context.Context, memberID int64) ([]int64, error) {
	now := time.Now()

	advertiserIDs, err := s.Redis.ZRangeByScore(ctx, s.redisKey(memberID), &redis.ZRangeBy{
		Min: strconv.FormatInt(now.Add(-24*time.Hour).Unix(), 10),
		Max: strconv.FormatInt(now.Unix(), 10),
	}).Result()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(advertiserIDs))
	for _, str := range advertiserIDs {
		advertiserID, err := strconv.ParseInt(str, 10, 64)
		if err != nil {
			continue
		}
		ids = append(ids, advertiserID)
	}
	return ids, nil
}

func (s *ClickedAdvertiserKV) Set(ctx context.Context, memberID int64, v []int64) error {

	panic("implement me")
}

func (s *ClickedAdvertiserKV) Del(ctx context.Context, memberID int64) error {

	panic("implement me")
}
