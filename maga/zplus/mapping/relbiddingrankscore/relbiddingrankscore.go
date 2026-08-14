package relbiddingrankscore

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type RelBiddingRankScoreLogic struct {
	*mapping.Paginator
	alpha float64
}

func New(name string, config map[string]string, alpha float64) *RelBiddingRankScoreLogic {
	res := &RelBiddingRankScoreLogic{
		Paginator: mapping.NewPaginator(name, config),
		alpha:     alpha,
	}
	res.Func = res.relbiddingRankscore
	return res
}

func (r *RelBiddingRankScoreLogic) relbiddingRankscore(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	r.calRankScore(ctx, requestCtx, user, items)

	return items, nil
}

func (r *RelBiddingRankScoreLogic) calRankScore(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	var maxRankScore float64
	plantTreeIdxs := make([]int, 0, 2)
	for key, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.GetRanking().RankScore = bizItem.GetRanking().ECPM
		if bizItem.GetBusiness().IsPlantTree {
			plantTreeIdxs = append(plantTreeIdxs, key)
			continue
		}

		rankScore := bizItem.GetRanking().ECPM

		if bizItem.Title == nil || bizItem.Title.Relation == nil {
			log.Errorf(ctx, "Title or Relation is nil for creativeId %v, skipping", key)
			continue
		}

		if r.alpha <= 0 {
			log.Errorf(ctx, "alpha is less than or equal to 0, skipping")
			continue
		}

		if bizItem.Title.Relation.RelationScore > 0 && r.alpha > 0 {
			rankScore = bizItem.GetRanking().ECPM + bizItem.Title.Relation.RelationScore*r.alpha
		}

		bizItem.GetRanking().RankScore = rankScore
		bizItem.GetRanking().ECPM = rankScore
		if rankScore > maxRankScore {
			maxRankScore = rankScore
		}
	}

	for i, idx := range plantTreeIdxs {
		delta := float64(len(plantTreeIdxs) - i)
		zplusItem.ZplusItem3(items[idx]).GetRanking().RankScore = maxRankScore + delta
		zplusItem.ZplusItem3(items[idx]).GetRanking().ECPM = maxRankScore + delta
	}
	return items, nil
}
