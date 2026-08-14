package extra

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	commonItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
)

type BuilderInterface interface {
	BuildExtra(ctx context.Context, requestCtx *model.FrameRequestContext, param *BuilderParam) (*commonItem.ZplusExtraInfo, error)
}

type ZoneBuilderInterface interface {
	buildTrackURLQueryInfo(ctx context.Context, param *BuilderParam, urlQueryInfo *model2.TrackURLQueryInfo)
	handlePersonalExtra(ctx context.Context, param *track.GenerateParam, extraInfo *commonItem.ZplusExtraInfo)
}
