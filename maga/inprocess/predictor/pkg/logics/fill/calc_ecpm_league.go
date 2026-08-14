package fill

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type CalcEcpmLeague struct {
	*model.FrameMappingLogic
}

func NewCalcEcpmLeague(name string, config map[string]string) *CalcEcpmLeague {
	l := &CalcEcpmLeague{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Process
	return l
}

func (m *CalcEcpmLeague) Process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	ocpcItemSize := 0
	ocpcItemNoCtrSize := 0
	ocpcItemNoCvrSize := 0
	cpcItemSize := 0
	cpcItemNoCtrSize := 0

	for _, item := range items {
		bf, _ := item.GetFloat64(ctx, util.Bf)
		ctr, _ := item.GetFloat64(ctx, util.Ctr)
		cvr, _ := item.GetFloat64(ctx, util.Cvr)
		gf := util.GetGF(ctx, requestCtx)
		costType := util.GetCostTypeInt32(ctx, item)

		bidOfCpa := util.GetBidOfCpaFloat32(ctx, item)

		bidPrice := util.GetBidPriceFloat32(ctx, item)
		modelConvRate := float64(0)
		modelConvRate0 := float64(0)
		estimateCpmBid := float32(0)
		estimateCpmBidRaw := float32(0)
		estimateCpmBidT1 := float32(0)
		estimateBid := float32(0)

		ecpmScore := float64(0)
		score := float64(0)

		switch costType {
		case util.BidTypeCPC:
			cpcItemSize += 1
			score = ctr
			ecpmScore = float64(bidPrice) * float64(ctr)
			if ctr == 0 {
				cpcItemNoCtrSize += 1
			}
		case util.BidTypeOCPC:
			ocpcItemSize += 1
			score = ctr
			estimateBid = float32(bidOfCpa) * float32(cvr) * float32(bf)
			ecpmScore = float64(estimateBid) * float64(ctr)
			if ctr == 0 {
				ocpcItemNoCtrSize += 1
			}
			if cvr == 0 {
				ocpcItemNoCvrSize += 1
			}
		case util.BidTypeOCPM:
			score = ctr
			modelConvRate = ctr * cvr
			modelConvRate0 = ctr * cvr
			item.SetFloat64(ctx, util.CtcvrOri, modelConvRate0)
			gf.EachCount(int64(modelConvRate*1000000), "plutus-predictor.score.ctcvrbase")
			gf.EachCount(int64(modelConvRate0*1000000), "plutus-predictor.score.ctcvrbase0")
			if modelConvRate0 > 0.1 {
				gf.Increament("plutus-predictor.big_score.ctcvrbase0.count")
			}
			if modelConvRate > 0.1 {
				gf.Increament("plutus-predictor.big_score.ctcvrbase.count")
			}

			estimateCpmBid = float32(bidOfCpa) * float32(modelConvRate) * float32(bf) * AdCpmBaseUnit
			estimateCpmBidRaw = estimateCpmBid
			estimateCpmBidT1 = estimateCpmBid
			ecpmScore = float64(estimateCpmBid) / AdCpmBaseUnit
		case util.BidTypeCPM:
			score = ctr
			ecpmScore = float64(bidPrice) / AdCpmBaseUnit
		default:
			log.Errorf(ctx, "costtypeerror:%v", costType)
		}
		item.SetFloat64(ctx, plutusModel.Ecpm, ecpmScore)
		item.SetFloat64(ctx, util.Score, score)
		item.SetFloat64(ctx, util.FinalCVR, cvr)
		item.SetFloat64(ctx, util.ModelCVR, cvr)
		item.SetFloat64(ctx, util.ModelConvRate, modelConvRate)
		item.SetFloat64(ctx, util.RankConvRate, modelConvRate0)
		item.SetFloat32(ctx, util.EstimateCpmBid, estimateCpmBid)
		item.SetFloat32(ctx, util.EstimateBid, estimateBid)

		item.SetFloat32(ctx, util.EstimateCpmBidRaw, estimateCpmBidRaw)
		item.SetFloat32(ctx, util.EstimateCpmBidT1, estimateCpmBidT1)
	}

	statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.ocpc.ItemSize", float64(ocpcItemSize))
	statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.ocpc.ItemNoCtrSize", float64(ocpcItemNoCtrSize))
	statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.ocpc.ItemNoCvrSize", float64(ocpcItemNoCvrSize))
	statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.cpc.ItemSize", float64(cpcItemSize))
	statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.cpc.ItemNoCtrSize", float64(cpcItemNoCtrSize))

	return nil
}
