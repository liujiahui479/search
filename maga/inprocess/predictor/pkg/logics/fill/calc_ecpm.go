package fill

import (
	"context"
	"math"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/logics/predict"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
)

const AdCpmBaseUnit = 1000

type CalcEcpm struct {
	*model.FrameMappingLogic
}

func NewCalcEcpm(name string, config map[string]string) *CalcEcpm {
	l := &CalcEcpm{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Process
	return l
}

type ItemViewNumber struct {
	item       *model.FrameItem
	viewNumber int64
}

func (m *CalcEcpm) Process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)

	advertiserIDList := config.GetStringArray("ecpc_ad_user_list", ",", []string{})
	advertiserIDSet := make(map[int64]struct{}, len(advertiserIDList))
	for _, advertiserID := range advertiserIDList {
		advertiserIDInt, err := strconv.Atoi(advertiserID)
		if err != nil {
			continue
		}
		advertiserIDSet[int64(advertiserIDInt)] = struct{}{}
	}

	ecpcBoostFactorRaw := config.GetString("ecpc_boost_factor", "1.0")
	ecpcBoostFactor, err := strconv.ParseFloat(ecpcBoostFactorRaw, 64)
	if err != nil {
		ecpcBoostFactor = 1.0
	}

	ecpcMinRaw := config.GetString("ecpc_min", "0.33")
	ecpcMin, err := strconv.ParseFloat(ecpcMinRaw, 64)
	if err != nil {
		ecpcMin = 0.33
	}

	ecpcMaxRaw := config.GetString("ecpc_max", "3.0")
	ecpcMax, err := strconv.ParseFloat(ecpcMaxRaw, 64)
	if err != nil {
		ecpcMax = 3.0
	}

	ocpcItemSize := 0
	ocpcItemNoCtrSize := 0
	ocpcItemNoCvrSize := 0

	cpcItemSize := 0
	cpcItemNoCtrSize := 0

	countEcpmMin := int64(0)
	countEcpmMax := int64(0)
	countExcpnormal := int64(0)

	for _, item := range items {

		bf, _ := item.GetFloat64(ctx, util.Bf)
		ctr, _ := item.GetFloat64(ctx, util.CtrMerge)
		cvr, _ := item.GetFloat64(ctx, util.CvrMerge)
		ctcvrMerge, _ := item.GetFloat64(ctx, util.CtcvrMerge)
		ctcvrMerges, _ := item.GetFloat64(ctx, util.CtcvrMerges)

		ecpcFactor := util.GetEcpcFactor(ctx, item)
		ecpcFactorFinal := float32(1)
		costType, _ := item.GetInt32(ctx, util.CostType)
		advertiserID := util.GetAdvertiserIDDefault(ctx, item)

		_, exists := advertiserIDSet[advertiserID]
		if exists && predict.IsOcpcOrCpc(costType) && (ecpcFactor > 0 && ecpcFactor < 1) {
			payMerge := util.GetPayMergeProb(ctx, item)
			ecpcFactorFinal = float32(payMerge) / ecpcFactor * float32(ecpcBoostFactor)
			ecpcFactorFinal = float32(math.Max(float64(ecpcFactorFinal), ecpcMin))
			ecpcFactorFinal = float32(math.Min(float64(ecpcFactorFinal), ecpcMax))
			util.SetEcpcFactorFinal(ctx, item, ecpcFactorFinal)
			statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.ecpcFactorFinal", float64(ecpcFactorFinal))
			statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.payMerge", float64(payMerge))
			statsd.TimeInMilliseconds("plutus-predictor.calc_ecpm.ecpcFactor", float64(ecpcFactor))
		}

		gf := util.GetGF(ctx, requestCtx)
		gf.EachCount(int64(ctr*1000000), "plutus-predictor.score.ctrMerge")
		gf.EachCount(int64(cvr*1000000), "plutus-predictor.score.cvrMerge")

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
		modelCVR := float64(0)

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
			modelCVR = cvr
			estimateBid = float32(bidOfCpa) * float32(modelCVR) * float32(bf) * ecpcFactorFinal
			ecpmScore = float64(estimateBid) * float64(ctr) * float64(ecpcFactorFinal)
			if ctr == 0 {
				ocpcItemNoCtrSize += 1
			}
			if cvr == 0 {
				ocpcItemNoCvrSize += 1
			}
		case util.BidTypeOCPM:
			modelConvRate = ctcvrMerges
			modelConvRate0 = ctcvrMerge

			item.SetFloat64(ctx, util.CtcvrOri, modelConvRate0)

			gf.EachCount(int64(modelConvRate*1000000), "plutus-predictor.score.ctcvrbasecali")
			gf.EachCount(int64(modelConvRate0*1000000), "plutus-predictor.score.ctcvrbase")
			if modelConvRate0 > 0.1 {
				gf.Increament("plutus-predictor.big_score.ctcvrbase.count")
			}
			if modelConvRate > 0.1 {
				gf.Increament("plutus-predictor.big_score.ctcvrbasecali.count")
			}

			estimateCpmBid = float32(bidOfCpa) * float32(modelConvRate) * float32(bf) * AdCpmBaseUnit
			estimateCpmBidRaw = estimateCpmBid
			if !util.GetIsBFExpGroup(ctx, item) {
				if zoneID == 8 || zoneID == 30 {
					if estimateCpmBid < 100 {
						countEcpmMin += 1
					} else if estimateCpmBid > 7000 {
						countEcpmMax += 1
					} else {
						countExcpnormal += 1
					}
					estimateCpmBid = float32(math.Max(float64(estimateCpmBid), float64(100)))
					estimateCpmBid = float32(math.Min(float64(estimateCpmBid), float64(7000)))
				} else {
					if estimateCpmBid < 40 {
						countEcpmMin += 1
					} else if estimateCpmBid > 5000 {
						countEcpmMax += 1
					} else {
						countExcpnormal += 1
					}
					estimateCpmBid = float32(math.Max(float64(estimateCpmBid), float64(40)))
					estimateCpmBid = float32(math.Min(float64(estimateCpmBid), float64(5000)))
				}
			}
			estimateCpmBidT1 = estimateCpmBid
			ecpmScore = float64(estimateCpmBid) / AdCpmBaseUnit
		case util.BidTypeCPM:
			ecpmScore = float64(bidPrice) / AdCpmBaseUnit
		default:
			log.Errorf(ctx, "costtypeerror:%v", costType)
		}
		item.SetFloat64(ctx, plutusModel.Ecpm, ecpmScore)
		item.SetFloat64(ctx, util.Score, score)
		item.SetFloat64(ctx, util.FinalCVR, modelCVR)
		item.SetFloat64(ctx, util.ModelCVR, modelCVR)
		item.SetFloat64(ctx, util.RankConvRate, modelConvRate0)
		item.SetFloat64(ctx, util.ModelConvRate, modelConvRate)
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
	statsd.Count("plutus-predictor.calc_ecpm.countEcpmMin", countEcpmMin)
	statsd.Count("plutus-predictor.calc_ecpm.countEcpmMax", countEcpmMax)
	statsd.Count("plutus-predictor.calc_ecpm.countExcpnormal", countExcpnormal)

	return nil
}
