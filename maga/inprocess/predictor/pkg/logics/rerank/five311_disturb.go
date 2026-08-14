package rerank

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/cafe/config"
)

type Five311Disturb struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewFive311Disturb(name string, config map[string]string, redisClient redis.Client) *Five311Disturb {
	l := &Five311Disturb{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *Five311Disturb) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	disturbMax := float64(config.GetInt("5311DisturbMax", 100)) / 100.0
	disturbMin := float64(config.GetInt("5311DisturbMin", 100)) / 100.0
	dupM := make(map[string]struct{}, 100)
	keyList := make([]string, 100)
	for _, item := range items {
		adID := util.GetAdID(ctx, item)
		key := fmt.Sprintf("avg_5311_score_list_%d", adID)
		if _, ok := dupM[key]; ok {
			continue
		}
		keyList = append(keyList, key)
	}
	values, _ := m.redisClient.MGet(ctx, keyList...).Result()
	avgM := make(map[string]int64, 100)
	for index, v := range values {
		switch data := v.(type) {
		case string:
			avg, ok := strconv.ParseInt(data, 10, 64)
			if ok == nil {
				avgM[keyList[index]] = avg
			}
		}
	}
	multipleScoreNumber5311 := config.GetInt("multipleScoreNumber5311", 100000000)
	for _, item := range items {
		score := int64(util.GetFive311Score(ctx, item) * float64(multipleScoreNumber5311))
		adID := util.GetAdID(ctx, item)
		key := fmt.Sprintf("avg_5311_score_list_%d", adID)
		if avg, ok := avgM[key]; ok {
			ratio := float64(score) / float64(avg)
			ratio = math.Max(ratio, disturbMin)
			ratio = math.Min(ratio, disturbMax)
			item.SetFloat64(ctx, util.Dis5311, ratio)
		}
	}
	return nil
}
