package rerank

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type AdjustCostRatio struct {
	*model.FrameMappingLogic
}

func NewAdjustCostRatio(name string, config map[string]string) *AdjustCostRatio {
	l := &AdjustCostRatio{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *AdjustCostRatio) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	gf := util.GetGF(ctx, requestCtx)

	for _, item := range items {
		costType, _ := item.GetInt32(ctx, util.CostType)
		if costType != util.BidTypeOCPM {
			continue
		}

		if zoneID == 8 {
			return nil
		}
		boostFactor := config.GetString("boost_factor", "1.0")
		boostFactor2, err := strconv.ParseFloat(boostFactor, 64)
		if err != nil {
			boostFactor2 = 1.0
		}
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(boostFactor2))
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		if productUID != 0 {
			gf.Gauge(boostFactor2*100, "plutus-predictor.AdjustCostRatio_boostFactor.%d", productUID)
		}
	}

	boostFactor := config.GetString("cpc_boost", "1.0")
	boostFactor2, err := strconv.ParseFloat(boostFactor, 64)
	if err != nil {
		boostFactor2 = 1.0
	}
	for _, item := range items {
		costType, _ := item.GetInt32(ctx, util.CostType)
		if !(costType == util.BidTypeCPC || costType == util.BidTypeOCPC) {
			continue
		}
		item.SetFloat64(ctx, util.Score, util.GetScore(ctx, item)*boostFactor2)
		gf.Gauge(boostFactor2*100, "plutus-predictor.cpc_boost")
	}
	return nil
}
