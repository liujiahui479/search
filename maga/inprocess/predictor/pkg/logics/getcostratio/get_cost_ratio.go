package getcostratio

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

const (
	ItemKeyBF = "bf"
)

type GetCostRatio struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewGetCostRatio(name string, config map[string]string, redisClient redis.Client) *GetCostRatio {
	l := &GetCostRatio{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *GetCostRatio) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	keyFormat := "%d"
	keyList := make([]string, 0, len(items))
	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		key := fmt.Sprintf(keyFormat, productUID)
		keyList = append(keyList, key)
	}
	values, _ := m.redisClient.MGet(ctx, keyList...).Result()
	for index, v := range values {
		costRatio := 1.0
		switch data := v.(type) {
		case nil:
		case string:
			costRatio2, err := strconv.ParseFloat(data, 64)
			if err == nil {
				costRatio = costRatio2
			}
		}
		items[index].SetFloat64(ctx, util.CostRatio, costRatio)
	}
	return nil
}
