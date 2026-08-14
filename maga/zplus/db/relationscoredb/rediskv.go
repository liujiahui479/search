package relationscoredb

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/v2/cryptor"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb/paginator"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RedisKVV2 struct {
	Rdb      redis.Cmdable                   `inject:"redis"`
	Src      db.BatchKV[Key, *item.Relation] `option:"source"`
	Expire   time.Duration                   `inject:"ttl"`
	PageSize int                             `inject:"pageSize"`
}

func (s *RedisKVV2) InitKV(config map[string]string) (any, error) {
	return paginator.New[Key, *zplusItem.Relation](s, s.PageSize), nil
}

func redisKey(key Key) string {
	return strings.Join([]string{
		"query", cryptor.Md5String(key.Query),
		"id", cryptor.Md5String(key.Title),
	}, ":")
}

func NewRedisKV(rdb redis.Cmdable, expire time.Duration, src db.BatchKV[Key, *item.Relation]) *RedisKVV2 {
	return &RedisKVV2{
		Rdb:    rdb,
		Expire: expire,
		Src:    src,
	}
}

func (s *RedisKVV2) Get(ctx context.Context, keys []Key) (map[Key]*item.Relation, error) {
	if len(keys) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	result := make(map[Key]*item.Relation, len(keys))
	misses := make([]Key, 0, len(keys))

	redisKeys := make([]string, 0, len(keys))
	for _, key := range keys {
		redisKeys = append(redisKeys, redisKey(key))
	}

	statsd.TimeInMilliseconds("zplus_engine.relevance.redis_kv.newkey.in.time", float64(len(keys)))

	resp, err := s.Rdb.MGet(ctx, redisKeys...).Result()
	if err != nil {
		return nil, err
	}

	for i, data := range resp {
		if data == nil {
			misses = append(misses, keys[i])
			continue
		}

		score, err := strconv.ParseFloat(data.(string), 64)
		if err != nil {
			return result, fmt.Errorf("parse float64: %w", err)
		}

		result[keys[i]] = &item.Relation{
			RelationScore: score,
			RelPredicted:  true,
		}
	}

	statsd.TimeInMilliseconds("zplus_engine.relevance.redis_kv.newkey.miss.time", float64(len(misses)))

	if s.Src == nil {
		return result, nil
	}

	if len(misses) == 0 {
		return result, nil
	}

	resultFromSource, err := s.Src.Get(ctx, misses)
	if err != nil {
		log.Errorf(ctx, "get relation score from source failed: %v", err)
	}

	for k, v := range resultFromSource {
		result[k] = v
	}

	go func() {
		backgroundCtx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err := s.Set(backgroundCtx, resultFromSource); err != nil {
			log.Warnf(backgroundCtx, "set relation score to redis: %v", err)
		}
	}()

	return result, nil
}

func (s *RedisKVV2) Set(ctx context.Context, kvs map[Key]*item.Relation) (errs error) {
	if len(kvs) == 0 {
		return nil
	}

	_, err := s.Rdb.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for key, relation := range kvs {

			if !relation.RelPredicted {
				continue
			}

			pipe.Set(ctx, redisKey(key), relation.RelationScore, s.Expire)
		}

		return nil
	})

	return err
}

func (s *RedisKVV2) Del(ctx context.Context, keys []Key) error { return nil }
