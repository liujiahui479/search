package itemredisfeature

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
)

type ItemAvgScore struct {
	*model.FrameMappingLogic
	redisClient redis.Client
	target      string
}

func NewItemAvgScore(name string, config map[string]string, redisClient redis.Client, actionType string) *ItemAvgScore {
	l := &ItemAvgScore{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
		target:            actionType,
	}
	l.MappingFunc = l.getItemFeature
	return l
}

func (r *ItemAvgScore) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 {
		return nil
	}
	keyList := make([]string, 0, len(items)*2)
	zoneID := util.GetZonIDInt32(ctx, requestCtx)
	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		var key1 string
		var key2 string
		productZone := fmt.Sprintf("%d#%d", productUID, zoneID)
		switch r.target {
		case "ItemAvgScore_ctr":
			key1 = "EffectClickScore_" + productZone
			key2 = "EffectClickCount_" + productZone
		case "ItemAvgScore_pay":
			key1 = "EffectPayScore_" + productZone
			key2 = "EffectPayCount_" + productZone
		}
		keyList = append(keyList, key1)
		keyList = append(keyList, key2)
	}
	values, _ := r.redisClient.MGet(ctx, keyList...).Result()
	if len(keyList) != len(values) {
		return nil
	}
	for i := 0; i < len(keyList); i += 2 {

		var avg float64
		var count int64

		switch vv := values[i].(type) {
		case string:
			avg1, err := strconv.ParseFloat(vv, 64)
			if err != nil {
				continue
			}
			avg = avg1
		default:
		}

		switch vv := values[i+1].(type) {
		case string:
			count1, err := strconv.ParseInt(vv, 10, 64)
			if err != nil {
				continue
			}
			count = count1
		default:
		}

		if count < 10000 {
			continue
		}

		items[i/2].SetFloat64(ctx, r.target, avg)
	}
	return nil
}
