package ecpmrankidx

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type EcpmRankIdxLogic struct {
	*mapping.Paginator
}

func New(name string, config map[string]string) *EcpmRankIdxLogic {
	res := &EcpmRankIdxLogic{
		Paginator: mapping.NewPaginator(name, config),
	}
	res.Func = res.getEcpmRankIdx
	return res
}

func (r *EcpmRankIdxLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getEcpmRankIdx
	return r, nil
}

func (r *EcpmRankIdxLogic) getEcpmRankIdx(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	for idx, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.GetRanking().EcpmIdx = idx
	}
	return items, nil
}
