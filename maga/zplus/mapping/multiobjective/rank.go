package multiobjective

import (
	"context"
	"fmt"
	"math"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
)

const (
	wholeCtrAvg = 0.12
)

type RankLogic struct {
	*filter.TelemetryFilter
	Float64ApolloKv db.KV[string, float64]
}

func NewRankLogic(name string, config map[string]string, float64ApolloKv db.KV[string, float64]) *RankLogic {
	res := &RankLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		Float64ApolloKv: float64ApolloKv,
	}
	res.TelemetryFilterFunc = res.Rank
	return res
}

func (r *RankLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	r.TelemetryFilterFunc = r.Rank
	float64KV, err := genericdb.NewApolloKV[float64]("zplus-alg-route", genericdb.ParseAsFloat64)
	if err != nil {
		return nil, err
	}
	r.Float64ApolloKv = float64KV
	return r, nil
}

func (r *RankLogic) dynamicTileStrategy(ctx context.Context, requestCtx *model.FrameRequestContext,
	user *model.FrameUser, commonItemList []*model.FrameItem, expFlagValue string,
) {
	ctrMultiWeight := 3.0
	ctrPowWeight := 0.66
	ecpmMultiWeight := 0.957
	moscoreMultiWeight := 1.0
	if apolloValue, kvErr := r.Float64ApolloKv.Get(ctx, "ctr_multi_weight"+expFlagValue); kvErr == nil {
		ctrMultiWeight = apolloValue
	}
	if apolloValue, kvErr := r.Float64ApolloKv.Get(ctx, "ctr_pow2_weight"+expFlagValue); kvErr == nil {
		ctrPowWeight = apolloValue
	}
	if ctrPowWeight < 0 || ctrPowWeight > 1 {

		ctrPowWeight = 0.66
	}
	if apolloValue, kvErr := r.Float64ApolloKv.Get(ctx, "ecpm_multi_weight"+expFlagValue); kvErr == nil {
		ecpmMultiWeight = apolloValue
	}
	if ecpmMultiWeight <= 0.001 {

		ecpmMultiWeight = 1.0
	}
	if apolloValue, kvErr := r.Float64ApolloKv.Get(ctx, "moscore_multi_weight"+expFlagValue); kvErr == nil {
		moscoreMultiWeight = apolloValue
	}

	avgCtr := 0.0
	sumCtr := 0.0
	for _, item := range commonItemList {
		bizItem := zplusItem.ZplusItem3(item)
		sumCtr += bizItem.Prediction.Ctr
	}
	if len(commonItemList) > 0 {
		avgCtr = sumCtr / float64(len(commonItemList))
	}

	for _, item := range commonItemList {

		bizItem := zplusItem.ZplusItem3(item)
		statsd.Gauge("zplus-engine.dynamic_title_ecpm_boost.0.ratio", bizItem.GetRanking().ECPM)
		tempCtrPowWeight := 1.0
		if bizItem.Prediction.Ctr > wholeCtrAvg {
			tempCtrPowWeight = ctrPowWeight
		}

		if avgCtr > 0 && avgCtr < 1 {
			bizItem.GetRanking().ECPM = max(0, ecpmMultiWeight*bizItem.GetRanking().ECPM+moscoreMultiWeight*bizItem.GetRanking().MOScore+ctrMultiWeight*math.Pow(bizItem.Prediction.Ctr, tempCtrPowWeight)/avgCtr*bizItem.Prediction.Ctr)
		} else {
			bizItem.GetRanking().ECPM = max(0, ecpmMultiWeight*bizItem.GetRanking().ECPM+moscoreMultiWeight*bizItem.GetRanking().MOScore+ctrMultiWeight*math.Pow(bizItem.Prediction.Ctr, tempCtrPowWeight))
		}

		statsd.Gauge(fmt.Sprintf("zplus-engine.dynamic_title_ecpm_boost.%s.ratio", expFlagValue), bizItem.GetRanking().ECPM)
	}
}

func (r *RankLogic) ReplaceEcpmByEcpmExp(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, commonItemList []*model.FrameItem) {
	for _, item := range commonItemList {
		bizItem := zplusItem.ZplusItem3(item)
		statsd.TimeInMilliseconds("zplus_engine.multi_objective.rawecpm.score", bizItem.GetRanking().ECPMExp-bizItem.GetRanking().ECPM)
		bizItem.GetRanking().ECPM = bizItem.GetRanking().ECPMExp

	}
}

func (r *RankLogic) Rank(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	plantTreeList, commonItemList := filter.SplitItemsByPlatTree(items)
	if requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_delall_stra"] == "1" {
		r.ReplaceEcpmByEcpmExp(ctx, requestCtx, user, commonItemList)
	} else {

		r.dynamicTileStrategy(ctx, requestCtx, user, commonItemList, "1")
	}

	sort.Sort(filter.OrderByECPMDesc(commonItemList))
	return append(plantTreeList, commonItemList...), nil
}
