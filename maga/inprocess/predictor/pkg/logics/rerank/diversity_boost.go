package rerank

import (
	"context"
	"math"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type DiversityBoost struct {
	*model.FrameMappingLogic
}

func NewDiversityBoost(name string, config map[string]string) *DiversityBoost {
	l := &DiversityBoost{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

func calcEntropy(m map[string]int) float64 {
	total := 0
	for _, v := range m {
		total += v
	}
	oriEntropy := float64(0)
	for _, v := range m {
		if v == 0 {
			continue
		}
		oriEntropy += -1 * float64(v) * 1.0 / float64(total) * math.Log2(float64(v)*1.0/float64(total))
	}
	return oriEntropy
}

func (m *DiversityBoost) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	userEffectSeqMap := util.GetUserEffectSeqMap(ctx, requestCtx)
	now := time.Now().Unix()
	mapDay := make(map[string]int)
	for k, v := range userEffectSeqMap {
		for _, v2 := range v {
			if now-v2 < 60*60*24 {
				if _, ok := mapDay[k]; !ok {
					mapDay[k] = 0
				}
				mapDay[k] += 1
			}
		}
	}

	if len(mapDay) == 0 {
		return nil
	}

	oriEntropy := calcEntropy(mapDay)

	for _, item := range items {
		productName := util.GetProductNameString(ctx, item)
		costType := util.GetCostTypeInt(ctx, item)

		if costType != util.BidTypeOCPM {
			continue
		}
		if _, ok := mapDay[productName]; !ok {
			mapDay[productName] = 0
		}
		mapDay[productName] += 1
		newEntropy := calcEntropy(mapDay)
		deltaEntropy := newEntropy - oriEntropy
		item.SetFloat64(ctx, util.DeltaEntropy, deltaEntropy)
		mapDay[productName] -= 1
	}
	return nil
}
