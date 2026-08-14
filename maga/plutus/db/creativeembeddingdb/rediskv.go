package creativeembeddingdb

import (
	"context"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/zai-proto/ai/common"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	rdbCacheExp = 60 * 60 * 6
)

type Key struct {
	DocType string
	Title   string
}

type RedisKV struct {
	Cache cache.Cache `inject:"cache"`

	Redis                  redis.Client                               `inject:"Redis"`
	EmbeddingServiceClient content_grpc.UnifiedEmbeddingServiceClient `inject:"embedding"`
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, []float32](r.Cache, r)
	}
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, key Key) ([]float32, error) {
	redisKey := crypto.MD5([]byte(key.DocType + "_" + key.Title))
	var score []float32
	result, _ := r.Redis.Get(ctx, redisKey).Result()
	if result != "" {
		_ = json.Unmarshal([]byte(result), &score)
	}
	if len(score) == 0 {

		score, _ = r.getCreativeEmbedding(ctx, key)
	}

	if len(score) > 0 {
		data, err := json.Marshal(score)
		if err == nil {
			r.Redis.SetEX(ctx, redisKey, string(data), time.Duration(rdbCacheExp)*time.Second)
		}
	}
	return score, nil
}

func (r *RedisKV) Set(ctx context.Context, key Key, value []float32) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, key Key) error {
	panic("implement me")
}

func (r *RedisKV) getCreativeEmbedding(ctx context.Context, key Key) ([]float32, error) {
	request := &content_grpc.UnifiedEmbeddingRequest{
		DocType:       content.DocType_Question,
		Text:          key.Title,
		EmbeddingType: common.EmbeddingType_TextTitleMoco64d,
	}
	if key.DocType == "article" {
		request.DocType = content.DocType_Article
	}
	var result []float32
	res, err := r.EmbeddingServiceClient.Embedding(ctx, request)
	if err != nil {
		return result, err
	}
	return res.GetEmbedding(), nil
}
