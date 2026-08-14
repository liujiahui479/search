package prefetch

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type PrefetchRankLogic struct {
	*mapping.Paginator
}

func NewPrefetchRankLogic(
	name string,
	config map[string]string,
) *PrefetchRankLogic {
	res := &PrefetchRankLogic{
		Paginator: mapping.NewPaginator(name, config),
	}
	res.Func = res.rank
	return res
}

func (p *PrefetchRankLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.rank
	return p, nil
}

func (p *PrefetchRankLogic) rank(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {

		plutusModel.SetSuggestion(ctx, item, plutusModel.RankSuggestionCPC)
	}

	return items, nil
}
