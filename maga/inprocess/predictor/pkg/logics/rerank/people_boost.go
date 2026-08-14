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

type PeopleBoost struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewPeopleBoost(name string, config map[string]string, redisClient redis.Client) *PeopleBoost {
	l := &PeopleBoost{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

//nolint:nilerr
func (m *PeopleBoost) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	statsd.Increment("plutus-predictor.PeopleBoost.1.count")
	memberID := util.GetMemberIDInt64(ctx, user)
	key := fmt.Sprintf("ef_ug_30_%d", memberID)
	value, err := m.redisClient.Get(ctx, key).Result()
	if err != nil {
		return nil
	}
	if value == "0" {
		return nil
	}
	statsd.Increment("plutus-predictor.PeopleBoost.0.count")

	boostFactor := config.GetString("people_boost_factor", "1.0")
	for _, item := range items {
		boostFactor2, err := strconv.ParseFloat(boostFactor, 64)
		if err != nil {
			boostFactor2 = 1.0
		}
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(boostFactor2))
	}
	return nil
}
