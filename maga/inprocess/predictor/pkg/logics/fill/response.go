package fill

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	api "git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
)

type ResponseLogic struct {
	*model.FrameMappingLogic
	name string
}

func NewResponseLogic(name string, config map[string]string) *ResponseLogic {
	l := &ResponseLogic{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping

	l.SetNeedSignal(true)
	l.name = name
	return l
}

func (m *ResponseLogic) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	resp := &api.PredictResponse{
		Scores: buildScores(requestCtx, ctx, items),
	}

	predictorContext := requestCtx.GetBizContext().Pandora.(*plutusContext.Context)
	predictorContext.PredictorResponse = resp
	return nil
}

func buildScores(requestCtx *model.FrameRequestContext, ctx context.Context, items []*model.FrameItem) []*api.Score {
	gf := util.GetGF(ctx, requestCtx)
	scores := make([]*api.Score, 0, len(items))
	zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	for _, item := range items {
		scores = append(scores, buildScore(ctx, item))
		if zoneID == 1620 {
			costType, _ := item.GetInt32(ctx, util.CostType)
			if costType == util.BidTypeCPM {
				gf.Increament("plutus-predictor.1620_cpm_ResponseLogic.count")
			}
		}
	}
	return scores
}

func buildAlgFactors(ctx context.Context, item *model.FrameItem) map[string]string {
	discount, ok := item.GetFloat64(ctx, util.Dis5311)
	if !ok {
		discount = 1.0
	}
	factors := map[string]string{
		"EcpcFactor":            strconv.FormatFloat(float64(util.GetEcpcFactor(ctx, item)), 'f', -1, 64),
		"PayMergeProb":          strconv.FormatFloat(float64(util.GetPayMergeProb(ctx, item)), 'f', -1, 64),
		"EcpcFactorFinal":       strconv.FormatFloat(float64(util.GetEcpcFactorFinal(ctx, item)), 'f', -1, 64),
		"BudgetFactor":          util.GetBFString(ctx, item),
		"IsOcpmNewAd":           strconv.FormatInt(int64(util.GetColdStartZeroAd(ctx, item)), 10),
		"OcpmNewAdEcpmBoost":    util.GetCszBoostRatioString(ctx, item),
		"OcpmNewAdCostDiscount": util.GetCszCostRatioString(ctx, item),

		"pOmMb0":        util.GetEstimateCpmBidRawString(ctx, item),
		"pOmMb1":        util.GetEstimateCpmBidT1String(ctx, item),
		"pOmMb2":        util.GetEstimateCpmBidString(ctx, item),
		"5311Score":     strconv.FormatInt(int64(util.GetFive311Score(ctx, item)*100), 10),
		"5311Discount":  strconv.FormatInt(int64(discount*100), 10),
		"regscore":      strconv.FormatFloat(util.GetRegScore(ctx, item), 'f', -1, 64),
		"OcpmPctr":      util.GetOcpmPctr(ctx, item),
		"CtcvrFnw":      util.GetCtcvrFnw(ctx, item),
		"CtcvrOri":      util.GetCtcvrOri(ctx, item),
		"caliscore8":    strconv.FormatFloat(util.GetCaliScore(ctx, item, "zone8"), 'f', -1, 64),
		"caliscore30":   strconv.FormatFloat(util.GetCaliScore(ctx, item, "zone30"), 'f', -1, 64),
		"caliscore105":  strconv.FormatFloat(util.GetCaliScore(ctx, item, "zone105"), 'f', -1, 64),
		"caliscoreNext": strconv.FormatFloat(util.GetCaliScore(ctx, item, "zoneNext"), 'f', -1, 64),
		"caliscore542":  strconv.FormatFloat(util.GetCaliScore(ctx, item, "zone542"), 'f', -1, 64),
		"model_ctr":     strconv.FormatFloat(util.GetScore(ctx, item), 'f', -1, 64),
		"model_cvr":     strconv.FormatFloat(util.GetModelCVR(ctx, item), 'f', -1, 64),
	}
	return factors
}

func buildScore(ctx context.Context, item *model.FrameItem) *api.Score {
	id := item.GetCommonItem().GetUniqueId()
	adID, _ := item.GetInt32(ctx, plutusModel.AdID)
	return &api.Score{
		AdId:           adID,
		CreativeId:     int32(id.Id),
		Score:          float32(util.GetScore(ctx, item)),
		ModelCtr:       float32(util.GetScore(ctx, item)),
		ModelCvr:       float32(util.GetModelCVR(ctx, item)),
		FinalCvr:       float32(util.GetFinalCVR(ctx, item)),
		ModelConvRate:  float32(util.GetModelConvRate(ctx, item)),
		RankConvRate:   float32(util.GetRankConvRate(ctx, item)),
		EstimateBid:    util.GetEstimateBid(ctx, item),
		EstimateCpmBid: util.GetEstimateCpmBid(ctx, item),
		Discount:       1,
		AderDiscount:   1,
		AderWeight:     1,
		NewAdBoost:     1,
		OcpmNewAd:      util.GetColdStartZeroAd(ctx, item),
		AlgFactors:     buildAlgFactors(ctx, item),
	}
}
