package prerank

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type PrerankItemBuilderLogic struct {
	*mapping.Paginator
}

func (r *PrerankItemBuilderLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.process
	return r, nil
}

func (r *PrerankItemBuilderLogic) process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	bizContext := zplusContext.ZplusContext3(requestCtx)
	bizContext.Internal.PrerankItems = items
	return items, nil
}
