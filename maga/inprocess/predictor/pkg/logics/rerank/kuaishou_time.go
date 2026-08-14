package rerank

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/box/statsd"
)

type KuaishouTime struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewKuaishouTime(name string, config map[string]string, redisClient redis.Client) *KuaishouTime {
	l := &KuaishouTime{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *KuaishouTime) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	hour := time.Now().Hour()
	factor := 0.7
	if hour >= 18 {
		factor = 1.2
	}
	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		if productUID == 1709804197313480 {
			item.SetFloat64(ctx, util.DisCountKuaishouTime, factor)
			statsd.Increment(fmt.Sprintf("plutus-predictor.KuaishouTime.%d.count", int(factor*100)))
		}
	}
	return nil
}
