package rerank

import (
	"context"
	"math"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type FreSuppress struct {
	*model.FrameMappingLogic
	param string
}

func NewFreSuppress(name string, config map[string]string, param string) *FreSuppress {
	l := &FreSuppress{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		param:             param,
	}
	l.MappingFunc = l.Mapping
	return l
}

//nolint:nilerr
func (m *FreSuppress) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)

	if !(zoneID == 30 || zoneID == 105) {
		return nil
	}

	userEffectSeqMap := util.GetUserEffectSeqMap(ctx, requestCtx)
	now := time.Now().Unix()
	md := make(map[string]int)
	for k, v := range userEffectSeqMap {
		for _, v2 := range v {
			if now-v2 < 60*60*24*3 {
				if _, ok := md[k]; !ok {
					md[k] = 0
				}
				md[k] += 1
			}
		}
	}

	param2, ok := strconv.ParseInt(m.param, 10, 64)
	if ok != nil {
		return nil
	}
	for _, item := range items {
		productName := util.GetProductNameString(ctx, item)
		costType := util.GetCostTypeInt(ctx, item)

		if costType != util.BidTypeOCPM {
			continue
		}

		v, ok := md[productName]
		if !ok || v == 0 {
			continue
		}

		discount := 1 / (1 + math.Exp(float64(v)/float64(param2)-3.5))
		item.SetFloat64(ctx, util.DisCountFreSuppress, discount)
	}
	return nil
}
