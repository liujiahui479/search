package deliverx_creative

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/spf13/cast"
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
	return fmt.Sprintf("user:deliverx:creative:queue:%d:%d", k.MemberID, k.ZoneID)
}

func (s *RedisKV) Get(ctx context.Context, k Key) ([]*Value, error) {
	key := redisKey(k)

	now := time.Now()
	rows, err := s.Redis.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
		Min: cast.ToString(now.Add(-24 * time.Hour).Unix()),
		Max: cast.ToString(now.Unix()),
	}).Result()
	if err != nil {
		log.Errorf(ctx, "get deliverx creative from redis failed, key: %s, err: %v", key, err)
		return nil, nil
	}
	res := make([]*Value, 0, len(rows))
	for _, row := range rows {
		rowSplit := strings.Split(cast.ToString(row.Member), ":")
		if len(rowSplit) != 3 {
			log.Errorf(ctx, "invalid deliverx creative member, key: %s, member: %v", key, row.Member)
			continue
		}
		res = append(res, &Value{
			ContentType: s.parseContentType(rowSplit[0]),
			ContentID:   cast.ToInt64(rowSplit[1]),
			CreativeID:  cast.ToInt64(rowSplit[2]),
			ActionTime:  cast.ToInt64(row.Score),
		})
	}

	return res, nil
}

func (s *RedisKV) parseContentType(contentType string) content.DocType_Type {
	switch contentType {
	case "post":
		return content.DocType_Article
	case "answer":
		return content.DocType_Answer
	case "pin":
		return content.DocType_Pin
	default:
		return content.DocType_Unknown
	}
}

func (s *RedisKV) Set(ctx context.Context, k Key, v []*Value) error {
	return nil
}

func (s *RedisKV) Del(ctx context.Context, k Key) error {
	return nil
}
