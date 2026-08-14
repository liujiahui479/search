package rank

import (
	"context"
	"fmt"
	"sort"

	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type CalRankScoreLogic struct {
	*filter.TelemetryFilter

	RedisKV             db.KV[struct{}, float64] `inject:"ecpmARedisKV"`
	discountCofKV       db.KV[zplusUser.AbID, float64]
	fn                  GetRankScoreFactorFunc
	LabKV               db.KV[string, *client.ZlabClient] `inject:"labKV"`
	RankScoreFactorFunc string                            `inject:"getRankScoreFactorFunc"`
	LabApolloKey        string                            `inject:"labApolloKey"`
}

func NewCalRankScoreLogic(
	name string,
	config map[string]string,
	aRedisKV db.KV[struct{}, float64],
	discountCofKV db.KV[zplusUser.AbID, float64],
	fn GetRankScoreFactorFunc,
) *CalRankScoreLogic {
	res := &CalRankScoreLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		RedisKV:         aRedisKV,
		discountCofKV:   discountCofKV,
		fn:              fn,
	}
	res.TelemetryFilterFunc = res.Filter
	return res
}

func (l *CalRankScoreLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	l.TelemetryFilterFunc = l.Filter

	l.discountCofKV = genericdb.NewAbParamKV[float64](l.LabApolloKey, l.LabKV)
	if l.RankScoreFactorFunc == "relationScoreFn" {
		l.fn = RelationScoreRankScoreFactorFunc
	} else if l.RankScoreFactorFunc == "ctcvrFn" {
		l.fn = CtcvrRankScoreFactorFunc
	} else {
		return nil, fmt.Errorf("rank CalRankScoreLogic unknown rank score factor func: %s", l.RankScoreFactorFunc)
	}

	return l, nil
}

func (l *CalRankScoreLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 || !zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.IsStrongDomainType() {
		return items, nil
	}

	a, err := l.RedisKV.Get(ctx, struct{}{})
	if err != nil {
		log.Errorf(ctx, "[EcpmRerankErr] get a err: %+v", err)
		return items, nil
	}

	discountCof, err := l.discountCofKV.Get(ctx, zplusUser.ZplusUser2(user.GetBizUser().Pandora).AbID)
	if err != nil {
		log.Errorf(ctx, "[EcpmRerankErr] get discount cof err: %+v", err)
		return items, nil
	}

	var maxRankScore float64
	plantTreeIdxs := make([]int, 0, 2)
	for key, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if bizItem.GetBusiness().IsPlantTree {
			plantTreeIdxs = append(plantTreeIdxs, key)
			continue
		}

		rankScore := l.calRankScore(bizItem, a, discountCof, l.fn(ctx, requestCtx, user, item.GetBizItem()))
		bizItem.GetRanking().RankScore = rankScore
		if rankScore > maxRankScore {
			maxRankScore = rankScore
		}
	}

	sort.Slice(plantTreeIdxs, func(i, j int) bool {
		ei := zplusItem.ZplusItem2(items[plantTreeIdxs[i]].GetBizItem().Pandora).GetRanking().ECPM
		ej := zplusItem.ZplusItem2(items[plantTreeIdxs[j]].GetBizItem().Pandora).GetRanking().ECPM
		if ei != ej {
			return ei > ej
		}
		return plantTreeIdxs[i] < plantTreeIdxs[j]
	})

	for i, idx := range plantTreeIdxs {
		delta := float64(len(plantTreeIdxs) - i)
		zplusItem.ZplusItem2(items[idx].GetBizItem().Pandora).GetRanking().RankScore = maxRankScore + delta
	}

	return items, nil
}

func (l *CalRankScoreLogic) calRankScore(bizItem *zplusItem.Item, a, discountCof, calFactor float64) (score float64) {
	if bizItem.GetBusiness().IsPlantTree {
		return 0
	}

	return bizItem.GetRanking().ECPM + a*calFactor*discountCof
}
