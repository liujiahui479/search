package ecpc

import (
	"context"
	"fmt"
	"math"
	"math/rand"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/pdvrdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type ECPCLogic struct {
	*mapping.Paginator

	PdvrKV     db.KV[int64, pdvrdb.Value] `inject:"PdvrKV"`
	Low        float64                    `inject:"low"`
	High       float64                    `inject:"high"`
	MaxClue    float64                    `inject:"maxClue"`
	ExpRatio   int                        `inject:"percent"`
	TailNumber int                        `inject:"tailNumber"`
}

func New(
	name string,
	config map[string]string,
	pdvr db.KV[int64, pdvrdb.Value],
	low float64,
	high float64,
	maxClue float64,
	tailNumber int,
	expRatio int,
) *ECPCLogic {
	res := &ECPCLogic{
		Paginator:  mapping.NewPaginator(name, config),
		PdvrKV:     pdvr,
		Low:        low,
		High:       high,
		MaxClue:    maxClue,
		TailNumber: tailNumber,
		ExpRatio:   expRatio,
	}
	res.Func = res.getECPCPrice
	return res
}

func (r *ECPCLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getECPCPrice
	return r, nil
}

//nolint:mnd
func (r *ECPCLogic) getECPCPrice(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		if bizItem.Promotion.EcpcStatus <= 0 {
			continue
		}

		r.updateDeepCvr(bizItem)

		ecpcFactor := 1.0
		if bizItem.Promotion.EcpcStatus == 2 {
			ecpcFactor = r.getEcpcClueBidRatio(ctx, bizItem)
			if ecpcFactor != 1.0 {
				statsd.Count(fmt.Sprintf(statsEcpcOrderCount, "ecpcFactor_clue"), int64(ecpcFactor*100))
			}
		}
		if bizItem.Promotion.EcpcStatus == 1 {
			ecpcFactor = r.getEcpcOrderBidRatio(bizItem)
			hitRatio := 100

			if !(rand.Intn(100) < r.ExpRatio && bizItem.Creative.CreativeID%2 == int64(r.TailNumber)) {
				ecpcFactor = 1.0
				hitRatio = 0
			}
			statsd.Count(fmt.Sprintf(statsEcpcOrderCount, "hit_ratio"), int64(hitRatio))

			if ecpcFactor == 1.0 {
				statsd.Increment(fmt.Sprintf(statsEcpcOrderCount, "ecpcFactor_1"))
			} else {
				statsd.Increment(fmt.Sprintf(statsEcpcOrderCount, "ecpcFactor_not_1"))
				statsd.Count(fmt.Sprintf(statsEcpcOrderEachCount, "ecpcFactor_order"), int64(ecpcFactor*100))
			}
		}
		bizItem.GetRanking().AlgFactor.Ecpc = ecpcFactor
	}

	return items, nil
}

func (r *ECPCLogic) updateDeepCvr(item *zplusItem.Item) {
	if item.Promotion.EcpcStatus == 1 {
		item.Prediction.DeepCvr = item.Prediction.OrderCvr
	}
}

//nolint:mnd
func (r *ECPCLogic) getEcpcClueBidRatio(ctx context.Context, item *zplusItem.Item) float64 {
	pDeepCvr := -1.0
	var historyDvr float64
	dvr, _ := r.PdvrKV.Get(ctx, item.Creative.CreativeID)

	if item.GetBill().OcpcSecondStage {
		historyDvr = dvr.OCPCClueCvr
		if item.Prediction.OcpxCvr > 0 {
			pDeepCvr = item.Prediction.DeepCvr / item.Prediction.OcpxCvr
		}
	}

	if !item.GetBill().OcpcSecondStage && item.Promotion.SearchCostType == promotion.CostTypeCPC {
		historyDvr = dvr.CPCClueCvr
		pDeepCvr = item.Prediction.DeepCvr
	}

	ecpcFactor := 1.0
	if isbizItemidPdvr(pDeepCvr, historyDvr) {
		ecpcFactor = pDeepCvr / historyDvr
	}

	item.Prediction.HistoryPDvr = historyDvr

	ecpcFactor = math.Min(r.MaxClue, math.Max(0.5, ecpcFactor))

	return ecpcFactor
}

func (r *ECPCLogic) getEcpcOrderBidRatio(item *zplusItem.Item) float64 {
	historyAvg := item.Prediction.HistoryPDvr
	if historyAvg == 0 {
		return 1.0
	}

	pDeepCvr := item.Prediction.OrderCvr
	if !(pDeepCvr > 0) || !(historyAvg > 0) {
		return 1.0
	}
	ecpcFactor := pDeepCvr / historyAvg

	ecpcFactor = math.Min(r.High, ecpcFactor)
	ecpcFactor = math.Max(r.Low, ecpcFactor)

	return ecpcFactor
}

func isbizItemidPdvr(pDeepCvr float64, historyDvr float64) bool {
	return pDeepCvr > 0 && pDeepCvr < 1 && historyDvr > 0 && historyDvr < 1
}

const (
	statsEcpcOrderCount     = "zplus_engine.ecpc.%s.count"
	statsEcpcOrderEachCount = "zplus_engine.ecpc.each_coumt.%s"
)
