package storefeature

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	baseredis "git.in.zhihu.com/go/base/redis"
	userpb "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	defaultEmbeddingLimit      = 700
	defaultEmbeddingTimeoutMs  = 15
	defaultEmbeddingVectorSize = 64
)

// @TYPE: feature_builder
type GetContentEmbedding struct {
	FeatureName string `config:"featureName"`
	Limit       int    `config:"limit"`
	TimeoutMs   int    `config:"timeoutMs"`

	ZplusEmbRedis   baseredis.Client `inject:"zplusEmbRedis"`
	NaturalEmbRedis baseredis.Client `inject:"naturalEmbRedis"`
}

func (g *GetContentEmbedding) Load(_ context.Context, _ string, _ map[string]string) error {
	if g.Limit <= 0 {
		g.Limit = defaultEmbeddingLimit
	}
	if g.TimeoutMs <= 0 {
		g.TimeoutMs = defaultEmbeddingTimeoutMs
	}
	return nil
}

func (g *GetContentEmbedding) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil || bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		return nil
	}

	behaviors := g.pickBehaviors(bizUser.Features.UserInfo.GetLastBehaviors())
	if len(behaviors) == 0 {
		return nil
	}
	if len(behaviors) > g.Limit {
		behaviors = behaviors[:g.Limit]
	}

	keyList := g.buildKeys(behaviors)
	if len(keyList) == 0 {
		return nil
	}

	redisClient := g.pickRedisClient()
	if redisClient == nil {
		return nil
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(g.TimeoutMs)*time.Millisecond)
	defer cancel()

	values, err := redisClient.MGet(timeoutCtx, keyList...).Result()
	if err != nil || len(values) != len(keyList) {
		return nil
	}

	embeddingList := make([][]float32, 0, len(values))
	for _, value := range values {
		strValue, ok := value.(string)
		if !ok || strValue == "" {
			continue
		}
		vector := parseEmbedding(strValue)
		if len(vector) != defaultEmbeddingVectorSize {
			continue
		}
		embeddingList = append(embeddingList, vector)
	}

	if bizUser.Features != nil {
		bizUser.Features.RecEmbedding.Store(g.FeatureName, embeddingList)
	}
	return nil
}

func (g *GetContentEmbedding) pickBehaviors(lastBehaviors *userpb.LastBehaviors) []*userpb.Behavior {
	if lastBehaviors == nil {
		return nil
	}
	switch {
	case strings.Contains(g.FeatureName, "zplus_view"):
		return lastBehaviors.GetLastViewZplus().GetBehaviors()
	case strings.Contains(g.FeatureName, "zplus_expose"):
		return lastBehaviors.GetLastExposeZplus().GetBehaviors()
	case strings.Contains(g.FeatureName, "natural_view"):
		return lastBehaviors.GetLastView().GetBehaviors()
	case strings.Contains(g.FeatureName, "natural_expose"):
		return lastBehaviors.GetLastExpose().GetBehaviors()
	case strings.Contains(g.FeatureName, "search_query"):
		return lastBehaviors.GetLastSearch().GetBehaviors()
	default:
		return nil
	}
}

func (g *GetContentEmbedding) buildKeys(behaviors []*userpb.Behavior) []string {
	now := time.Now()
	keyList := make([]string, 0, len(behaviors))
	for _, behavior := range behaviors {
		eventTime := time.Unix(behavior.GetBehaviorItem().GetTime().GetZaServerTime()/1000, 0)
		if !g.inDuration(now.Sub(eventTime)) {
			continue
		}

		if strings.Contains(g.FeatureName, "search_query") {
			targetID := behavior.GetBehaviorItem().GetTarget().GetTargetId()
			key := fmt.Sprintf("QUEYR:%s", targetID)
			if strings.Contains(key, "小米su7ultra") {
				continue
			}
			keyList = append(keyList, key)
			continue
		}

		doc := behavior.GetContentInfo().GetAi().GetDocIdentity()
		keyList = append(keyList, fmt.Sprintf("%d#%d", doc.GetId(), doc.GetDocType()))
	}
	return keyList
}

func (g *GetContentEmbedding) inDuration(duration time.Duration) bool {
	switch {
	case strings.HasSuffix(g.FeatureName, "1d"):
		return duration < 24*time.Hour
	case strings.HasSuffix(g.FeatureName, "7d"):
		return duration < 7*24*time.Hour
	case strings.HasSuffix(g.FeatureName, "14d"):
		return duration < 14*24*time.Hour
	case strings.HasSuffix(g.FeatureName, "30d"):
		return duration < 30*24*time.Hour
	default:
		return false
	}
}

func (g *GetContentEmbedding) pickRedisClient() baseredis.Client {
	if strings.Contains(g.FeatureName, "zplus") {
		return g.ZplusEmbRedis
	}
	if strings.Contains(g.FeatureName, "natural") || strings.Contains(g.FeatureName, "search_query") {
		return g.NaturalEmbRedis
	}
	return nil
}

func parseEmbedding(value string) []float32 {
	parts := strings.Split(value, ",")
	result := make([]float32, 0, len(parts))
	for _, part := range parts {
		v, err := strconv.ParseFloat(part, 32)
		if err != nil {
			return nil
		}
		result = append(result, float32(v))
	}
	return result
}
