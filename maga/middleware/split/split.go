package split

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/split/common"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type SplitChild interface {
	GenSplitFunc(next SplitFunc) SplitFunc
}

type SplitFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error)

type SplitParentLogic struct {
	*model.FrameSplitLogic
	zplusChild   SplitFunc
	plutusChild  SplitFunc
	adxChild     SplitFunc
	defaultChild SplitFunc
}

func NewSplitParentLogic(name string, config map[string]string, process any) (any, error) {
	var s maga.Split = process.(maga.Split)

	commonChildren := []SplitChild{common.NewLogger(name), common.NewTelemetry(name, config)}

	var defaultSplitFunc SplitFunc = s.ProcessSplit
	for _, child := range commonChildren {
		defaultSplitFunc = child.GenSplitFunc(defaultSplitFunc)
	}

	res := &SplitParentLogic{
		FrameSplitLogic: model.NewFrameSplitLogic(name, config),
		zplusChild:      defaultSplitFunc,
		plutusChild:     defaultSplitFunc,
		adxChild:        defaultSplitFunc,
		defaultChild:    defaultSplitFunc,
	}
	res.SplitFunc = res.parent

	return res, nil
}

func (s *SplitParentLogic) parent(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error) {
	switch requestCtx.GetBizContext().Pandora.(type) {
	case *zplusContext.Context:
		return s.zplusChild(ctx, requestCtx, user, items)
	case *plutusContext.Context:
		return s.plutusChild(ctx, requestCtx, user, items)
	case *adxContext.Context:
		return s.adxChild(ctx, requestCtx, user, items)
	}

	return s.defaultChild(ctx, requestCtx, user, items)
}
