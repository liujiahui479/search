package merge

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/merge/common"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type MergeChild interface {
	GenMergeFunc(next MergeFunc) MergeFunc
}

type MergeFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)

type MergeParentLogic struct {
	*model.FrameMergeLogic
	zplusChild   MergeFunc
	plutusChild  MergeFunc
	adxChild     MergeFunc
	defaultChild MergeFunc
}

func NewMergeParentLogic(name string, config map[string]string, process any) (any, error) {
	var m maga.Merge = process.(maga.Merge)

	commonChildren := []MergeChild{common.NewLogger(name), common.NewTelemetry(name, config)}

	var defaultMergeFunc MergeFunc = m.ProcessMerge
	for _, child := range commonChildren {
		defaultMergeFunc = child.GenMergeFunc(defaultMergeFunc)
	}

	res := &MergeParentLogic{
		FrameMergeLogic: model.NewFrameMergeLogic(name, config),
		zplusChild:      defaultMergeFunc,
		plutusChild:     defaultMergeFunc,
		adxChild:        defaultMergeFunc,
		defaultChild:    defaultMergeFunc,
	}
	res.MergeFunc = res.parent

	return res, nil
}

func (m *MergeParentLogic) parent(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	switch requestCtx.GetBizContext().Pandora.(type) {
	case *zplusContext.Context:
		return m.zplusChild(ctx, requestCtx, user, itemLists)
	case *plutusContext.Context:
		return m.plutusChild(ctx, requestCtx, user, itemLists)
	case *adxContext.Context:
		return m.adxChild(ctx, requestCtx, user, itemLists)
	}

	return m.defaultChild(ctx, requestCtx, user, itemLists)
}
