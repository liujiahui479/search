package itemstatisticsdb

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	itemModel "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/go-redis/redis/v8"
)

const (
	StatisticsFeature = "statistics_feature"
)

type ItemStatisticsKV struct {
	Cache       cache.Cache   `inject:"cache"`
	CacheClient redis.Cmdable `inject:"redis"`
}

func (s *ItemStatisticsKV) InitKV(config map[string]string) (any, error) {
	if s.Cache.Capacity > 0 {
		return cache.NewBatchCache(s.Cache, s)
	}
	return s, nil
}

func (s *ItemStatisticsKV) Get(ctx context.Context, ids []model.FrameUniqueID) (result map[model.FrameUniqueID]map[string]int64, err error) {
	result = make(map[model.FrameUniqueID]map[string]int64, len(ids))

	if len(ids) == 0 {
		return result, nil
	}

	pipe := s.CacheClient.Pipeline()

	keys := make([]string, len(ids))
	cmds := make([]*redis.StringStringMapCmd, len(ids))

	for i, id := range ids {
		key := s.buildRedisKey(10001, id)
		keys[i] = key
		cmds[i] = pipe.HGetAll(ctx, key)
	}

	_, err = pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to execute pipeline: %w", err)
	}

	for i, cmd := range cmds {
		hashData, err := cmd.Result()
		if err != nil {

			if err == redis.Nil {
				continue
			}

			log.Warnf(ctx, "failed to get hash data for key %s: %v", keys[i], err)
			continue
		}

		statistics := make(map[string]int64, len(hashData))
		for field, value := range hashData {
			intValue, parseErr := strconv.ParseInt(value, 10, 64)
			if parseErr != nil {

				continue
			}
			statistics[field] = intValue
		}

		if len(statistics) > 0 {
			result[ids[i]] = statistics
		}
	}

	return result, nil
}

func (s *ItemStatisticsKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]map[string]int64) error {
	return nil
}

func (s *ItemStatisticsKV) Del(ctx context.Context, ids []model.FrameUniqueID) error {
	return nil
}

func (s *ItemStatisticsKV) buildRedisKey(zoneID int64, id model.FrameUniqueID) string {

	docType := itemModel.DocTypeToString(id.DocType)
	return fmt.Sprintf("ad-zp-feature:%d:%d:%s", zoneID, id.Id, docType)
}

func generateKey(key string, token string, statisticsKey string) string {
	return fmt.Sprintf("%s-%s_%s", key, token, statisticsKey)
}

func GenerateImageViewKey(token string) string {
	return generateKey("image", token, "view")
}

func GenerateImageClickKey(token string) string {
	return generateKey("image", token, "click")
}

func GenerateTagViewKey(token string) string {
	return generateKey("tag", token, "view")
}

func GenerateTagClickKey(token string) string {
	return generateKey("tag", token, "click")
}

func GenerateStyleViewKey(token string) string {
	return generateKey("style", token, "view")
}

func GenerateStyleClickKey(token string) string {
	return generateKey("style", token, "click")
}

func GetStatisticsFeature(ctx context.Context, item *model.FrameItem) map[string]int64 {
	statisticsFeature, _ := item.GetMap(ctx, StatisticsFeature)
	statisticsFeature1, ok := statisticsFeature.(map[string]int64)
	if !ok {
		return nil
	}
	return statisticsFeature1
}

func SetStatisticsFeature(ctx context.Context, item *model.FrameItem, statisticsFeature map[string]int64) {
	item.SetMap(ctx, StatisticsFeature, statisticsFeature)
}
