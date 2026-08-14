package rerank

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/box/statsd"
	"git.in.zhihu.com/go/cafe/config"
)

type InstallBoost struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewInstallBoost(name string, config map[string]string, redisClient redis.Client) *InstallBoost {
	l := &InstallBoost{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

//nolint:nilerr
func (m *InstallBoost) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	statsd.Increment("plutus-predictor.InstallBoost.0.count")
	memberID := util.GetMemberIDInt64(ctx, user)
	key := fmt.Sprintf("ad_app_30_%d", memberID)
	value, err := m.redisClient.Get(ctx, key).Result()
	if err != nil {
		return nil
	}
	pm := make(map[int64]struct{}, 0)
	v1 := strings.Split(value, ",")
	for _, v2 := range v1 {
		switch v2 {
		case "明日方舟（安卓）":
			pm[1559203992648355] = struct{}{}
		case "逆水寒":
			pm[1687162053891108] = struct{}{}
		case "原神":
			pm[1515498867537087] = struct{}{}
		case "快手（安卓）":
			pm[1709804197313480] = struct{}{}
		case "星穹铁道":
			pm[1706754366788602] = struct{}{}
			pm[1707022959278360] = struct{}{}
			pm[1707023022835050] = struct{}{}
		}
	}

	boostFactor := config.GetString("install_boost_factor", "1.0")
	for _, item := range items {
		boostFactor2, err := strconv.ParseFloat(boostFactor, 64)
		if err != nil {
			boostFactor2 = 1.0
		}
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		if productUID != 0 {
			if _, ok := pm[productUID]; ok {
				item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(boostFactor2))
				statsd.Increment(fmt.Sprintf("plutus-predictor.InstallBoost.%d.count", productUID))
			}
		}
	}
	return nil
}
