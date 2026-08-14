package storefeature

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	baseredis "git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	defaultContentImageTimeoutMs = 12
	maxImageEmbeddingCount       = 7
)

// @TYPE: feature_builder
type ContentImageFeature struct {
	ImageRedis baseredis.Client `inject:"zplusClickCardRedis"`
	TimeoutMs  int              `config:"timeoutMs"`
}

func (c *ContentImageFeature) Load(_ context.Context, _ string, _ map[string]string) error {
	if c.TimeoutMs <= 0 {
		c.TimeoutMs = defaultContentImageTimeoutMs
	}
	return nil
}

func (c *ContentImageFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 || c.ImageRedis == nil {
		return nil
	}

	keys := make([]string, 0, len(items))
	for _, item := range items {
		keys = append(keys, fmt.Sprintf("content_agg_img_%d", zplusItem.ZplusItem3(item).Creative.ContentID))
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(c.TimeoutMs)*time.Millisecond)
	defer cancel()
	values, err := c.ImageRedis.MGet(timeoutCtx, keys...).Result()
	if err != nil || len(values) != len(keys) {
		return nil
	}

	byKey := make(map[string]string, len(values))
	for idx, val := range values {
		if s, ok := val.(string); ok && s != "" {
			byKey[keys[idx]] = s
		}
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		key := fmt.Sprintf("content_agg_img_%d", bizItem.Creative.ContentID)
		raw := byKey[key]
		if raw == "" {
			continue
		}

		_, emb := parseImageAgg(raw)
		if len(emb) == 0 {
			continue
		}

		contentInfo := bizItem.GetContent().GetFeatureInfo().GetContentInfo()
		if contentInfo.ZplusInfo == nil {
			contentInfo.ZplusInfo = &content.ZplusInfo{}
		}
		if contentInfo.ZplusInfo.ImagesInfo == nil {
			contentInfo.ZplusInfo.ImagesInfo = &content.ImagesInfo{}
		}
		contentInfo.ZplusInfo.ImagesInfo.DynamicImageAvgEmbedding = emb
	}
	return nil
}

func parseImageAgg(raw string) (float32, []float32) {
	parts := strings.Split(raw, "&")
	if len(parts) > maxImageEmbeddingCount {
		parts = parts[:maxImageEmbeddingCount]
	}

	levelSum := float32(0)
	vectors := make([][]float32, 0, len(parts))
	for _, part := range parts {
		pair := strings.Split(part, "#")
		if len(pair) != 2 {
			continue
		}
		lv, err := strconv.ParseFloat(pair[0], 32)
		if err != nil {
			continue
		}
		vec := parseEmbedding(pair[1])
		if len(vec) == 0 {
			continue
		}
		levelSum += float32(lv)
		vectors = append(vectors, vec)
	}
	if len(vectors) == 0 {
		return 0, nil
	}

	avg := make([]float32, len(vectors[0]))
	for _, vec := range vectors {
		if len(vec) != len(avg) {
			continue
		}
		for i := range vec {
			avg[i] += vec[i]
		}
	}
	for i := range avg {
		avg[i] /= float32(len(vectors))
	}
	return levelSum / float32(len(vectors)), avg
}
