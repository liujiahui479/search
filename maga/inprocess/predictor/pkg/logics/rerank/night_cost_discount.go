package rerank

import (
	"context"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/cafe/config"
)

type NightCostDiscount struct {
	*model.FrameMappingLogic
}

func NewNightCostDiscount(name string, config map[string]string) *NightCostDiscount {
	l := &NightCostDiscount{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

//nolint:nilerr
func (m *NightCostDiscount) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	nightCostDiscount := config.GetString("night_cost_distcount", "1.0")
	nightCostDiscount2, err := strconv.ParseFloat(nightCostDiscount, 64)
	if err != nil {
		return nil
	}
	nightCostDistcountHour := config.GetInt("night_cost_distcount_hour", -1)

	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		costType, _ := item.GetInt32(ctx, util.CostType)

		if costType != util.BidTypeOCPM {
			continue
		}

		if productUID != 1715325165620850 {
			continue
		}

		hour := time.Now().Hour()
		if hour <= nightCostDistcountHour {
			item.SetFloat64(ctx, util.DisCountNightCost, nightCostDiscount2)
		} else {
			item.SetFloat64(ctx, util.DisCountNightCost, 1.0)
		}
	}
	return nil
}
