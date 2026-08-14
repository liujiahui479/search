package rank

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type GetRankScoreFactorFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items *modelItem.Item) float64

func CtcvrRankScoreFactorFunc(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, item *modelItem.Item) float64 {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	return bizItem.Prediction.Ctr * bizItem.Prediction.Cvr
}

func RelationScoreRankScoreFactorFunc(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, item *modelItem.Item) float64 {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	if bizItem.Title == nil || bizItem.Title.Relation == nil {
		return 0
	}

	return bizItem.Title.Relation.RelationScore
}
