package coldstartzero

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

const (
	boostKeyFormat    = "ad-effect-pid:cold-start:flow:%d:test:%s:value"
	discountKeyFormat = "ad-effect-pid:cold-start:cost:%d:test:%s:value"
)

type ColdStartZeroGetter struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewColdStartZeroGetter(name string, config map[string]string, redisClient redis.Client) *ColdStartZeroGetter {
	l := &ColdStartZeroGetter{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func decodeCoeff(v interface{}, dft float64) float64 {
	res := dft
	switch data := v.(type) {
	case nil:
	case string:
		if coef, err := strconv.ParseFloat(data, 64); err == nil {
			res = coef
		}
	}
	return res
}

func (m *ColdStartZeroGetter) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	keyList := make([]string, 0, len(items))
	date := time.Now().Format("20060102")
	for _, item := range items {
		adID, _ := item.GetInt32(ctx, plutusModel.AdID)
		keyList = append(keyList, fmt.Sprintf(boostKeyFormat, adID, date))
		keyList = append(keyList, fmt.Sprintf(discountKeyFormat, adID, date))
	}
	statsd.Increment("plutus-predictor.cold_start_zero_getter.effect-pid")
	statsd.TimeInMilliseconds("plutus-predictor.cold_start_zero_getter.effect-pid.size", float64(len(keyList)))
	values, _ := m.redisClient.MGet(ctx, keyList...).Result()
	if len(values) != 2*len(items) {
		return nil
	}
	for index, item := range items {
		boostRatio := decodeCoeff(values[2*index], 1.0)
		costRatio := decodeCoeff(values[2*index+1], 1.0)
		item.SetFloat64(ctx, util.CszBoostRatio, boostRatio)
		item.SetFloat64(ctx, util.CszCostRatio, costRatio)
	}
	return nil
}
