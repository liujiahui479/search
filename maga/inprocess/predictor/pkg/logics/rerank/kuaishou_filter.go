package rerank

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/box/statsd"
	"git.in.zhihu.com/go/cafe/config"
)

type KuaishouFilter struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewKuaishouFilter(name string, config map[string]string, redisClient redis.Client) *KuaishouFilter {
	l := &KuaishouFilter{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *KuaishouFilter) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	memberID := util.GetMemberIDInt64(ctx, user)

	boostFactor := config.GetString("KuaishouFilter_boostFactor", "1.0")
	boostFactor2, err := strconv.ParseFloat(boostFactor, 64)
	if err != nil {
		boostFactor2 = 1.0
	}

	boostFactor = config.GetString("KuaishouFilter_suppressFactor", "1.0")
	suppressFactor, err := strconv.ParseFloat(boostFactor, 64)
	if err != nil {
		suppressFactor = 1.0
	}

	key := fmt.Sprintf("ks-feats:%d", memberID)
	value, err := m.redisClient.Get(ctx, key).Result()

	var factor float64
	if err == nil && value != "" {
		factor = boostFactor2
	} else {
		factor = suppressFactor
	}

	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		if productUID == 1709804197313480 {
			item.SetFloat64(ctx, util.DisCountKuaishou, factor)
			statsd.Increment(fmt.Sprintf("plutus-predictor.KuaishouFilter.%d.count", int(factor*100)))
		}
	}
	return nil
}
