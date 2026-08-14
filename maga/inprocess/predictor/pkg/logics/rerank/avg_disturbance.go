package rerank

import (
	"context"
	"math"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/cafe/config"
)

type AvgDisturbance struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewAvgDisturbance(name string, config map[string]string) *AvgDisturbance {
	l := &AvgDisturbance{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *AvgDisturbance) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	maxRatio := float64(config.GetInt("ItemAvgScore_ctr_max_ratio", 100)) / 100
	minRatio := float64(config.GetInt("ItemAvgScore_ctr_min_ratio", 100)) / 100

	for _, item := range items {
		costType, _ := item.GetInt32(ctx, util.CostType)
		if costType != util.BidTypeOCPM {
			continue
		}
		ctcvr, ok := item.GetFloat64(ctx, util.ModelConvRate)
		if !ok {
			continue
		}
		item.SetFloat64(ctx, util.ScoreClickBefore, ctcvr)
		item.SetFloat64(ctx, util.ScoreClickAfter, ctcvr)

		pctr, ok := item.GetFloat64(ctx, util.Ocpm_pCTR)
		if !ok {
			continue
		}
		avg, ok := item.GetFloat64(ctx, "ItemAvgScore_ctr")
		if !ok {
			continue
		}
		if avg == 0 {
			continue
		}

		ratio := pctr / avg
		ratio = math.Min(ratio, maxRatio)
		ratio = math.Max(ratio, minRatio)
		item.SetFloat64(ctx, util.ScoreClickAfter, ctcvr*ratio)
	}
	return nil
}
