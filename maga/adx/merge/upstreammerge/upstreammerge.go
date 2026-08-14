package upstreammerge

import (
	"context"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: recall
type UpstreamMerge struct {
	*model.FrameRecaller
}

func (u *UpstreamMerge) InitLogic(name string, config map[string]string) (any, error) {
	u.FrameRecaller = model.NewFrameRecaller(name, config)
	u.GetListFunc = u.merge
	return u, nil
}

func (u *UpstreamMerge) merge(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) ([]*model.FrameItem, error) {
	return adxContext.AdxContext(requestCtx.GetBizContext().Pandora).Items, nil
}
