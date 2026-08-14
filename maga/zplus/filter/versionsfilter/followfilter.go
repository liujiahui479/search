package versionsfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const minVersion = "11.0.0"

type FollowVersionFilter struct{}

func (f *FollowVersionFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !f.isSupportVersion(ctx, requestCtx) {
		return nil, nil
	}

	return items, nil
}

func (f *FollowVersionFilter) isSupportVersion(_ context.Context, requestCtx *model.FrameRequestContext) bool {
	return version.Compare(requestCtx.GetBizContext().ClientVersion, minVersion)
}
