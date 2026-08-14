package recall

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type RetrievalFromContextLeague struct {
	*model.FrameGetListLogic
}

func NewRetrievalFromContextLeague(name string, config map[string]string) *RetrievalFromContextLeague {
	l := &RetrievalFromContextLeague{
		FrameGetListLogic: model.FrameNewGetListLogic(name, config),
	}
	l.GetListFunc = l.recall
	l.BizNodeType = "recall"
	return l
}

//nolint:errcheck
func (r *RetrievalFromContextLeague) recall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	gf := util.GetGF(ctx, requestCtx)
	items, ok := user.DataMap().GetMap(ctx, "items")
	if !ok {
		return nil, errors.New("invalid items")
	}
	items2 := items.([]*model.FrameItem)
	gf.EachCount(int64(len(items2)), "plutus-predictor.retrieval.fromrequest")

	return items2, nil
}
