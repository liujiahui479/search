package titlefeaturedb

import (
	"context"
	"fmt"
	"strings"

	"github.com/duke-git/lancet/v2/cryptor"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type RedisBatchKV struct {
	Rdb       redis.Cmdable `inject:"Redis"`
	CacheConf cache.Cache   `inject:"cache"`
}

func NewRedisBatchKV(rdb redis.Cmdable) *RedisBatchKV {
	return &RedisBatchKV{Rdb: rdb}
}

func (s *RedisBatchKV) InitKV(config map[string]string) (any, error) {
	if s.CacheConf.Capacity <= 0 {
		return nil, fmt.Errorf("titlefeaturedb redis cache capacity id %d", s.CacheConf.Capacity)
	}
	return cache.NewBatchCache(s.CacheConf, s)
}

func (s *RedisBatchKV) Get(ctx context.Context, titles []string) (map[string]*Feature, error) {
	if len(titles) == 0 {
		return make(map[string]*Feature), nil
	}

	embeddingKeys := make([]string, 0, len(titles))
	segmentKeys := make([]string, 0, len(titles))
	for _, title := range titles {
		titleMD5 := cryptor.Md5String(title)
		embeddingKeys = append(embeddingKeys, embeddingRedisKey(titleMD5))
		segmentKeys = append(segmentKeys, segmentRedisKey(titleMD5))
	}

	embeddingResult, err := s.Rdb.MGet(ctx, embeddingKeys...).Result()
	if err != nil {
		return nil, fmt.Errorf("get embedding failed: %w", err)
	}

	segmentResult, err := s.Rdb.MGet(ctx, segmentKeys...).Result()
	if err != nil {
		return nil, fmt.Errorf("get segment failed: %w", err)
	}

	features := make(map[string]*Feature, len(titles))
	for i := range embeddingResult {
		embedding, err := parseEmbedding(embeddingResult[i])
		if err != nil {
			return nil, fmt.Errorf("parse embedding failed: %w", err)
		}

		segment, err := parseSegment(segmentResult[i])
		if err != nil {
			return nil, fmt.Errorf("parse segment failed: %w", err)
		}

		features[titles[i]] = &Feature{Segment: segment, Embedding: embedding}
	}

	return features, nil
}

func parseEmbedding(data interface{}) ([]float64, error) {
	if data == nil {
		return nil, nil
	}

	str, ok := data.(string)
	if !ok {
		return nil, fmt.Errorf("invalid embedding type: %T", data)
	}

	var embedding []float64
	if err := json.Unmarshal(byteconv.StringToBytes(str), &embedding); err != nil {
		return nil, fmt.Errorf("unmarshal embedding failed: %w", err)
	}

	return embedding, nil
}

func parseSegment(data interface{}) ([]byte, error) {
	if data == nil {
		return nil, nil
	}

	str, ok := data.(string)
	if !ok {
		return nil, fmt.Errorf("invalid segment type: %T", data)
	}

	return byteconv.StringToBytes(str), nil
}

func embeddingRedisKey(titleMd5 string) string {
	return strings.Join([]string{"content_deliver_index.dt", titleMd5, "embedding"}, ".")
}

func segmentRedisKey(titleMd5 string) string {
	return strings.Join([]string{"content_deliver_index.dt", titleMd5, "segment"}, ".")
}

func (s *RedisBatchKV) Set(ctx context.Context, kvs map[string]*Feature) error {
	return nil
}

func (s *RedisBatchKV) Del(ctx context.Context, keys []string) error {
	return nil
}
