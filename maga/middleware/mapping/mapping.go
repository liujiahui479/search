package mapping

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/mapping/common"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type MappingChild interface {
	GenMappingFunc(next MappingFunc) MappingFunc
}

type MappingFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error

type MappingParentLogic struct {
	*model.FrameMappingLogic
	zplusChild   MappingFunc
	plutusChild  MappingFunc
	adxChild     MappingFunc
	defaultChild MappingFunc
}

func NewMappingParentLogic(name string, config map[string]string, process any) (any, error) {
	var m maga.Mapping = process.(maga.Mapping)

	commonChildren := []MappingChild{common.NewPaginator(name, config), common.NewLogger(name), common.NewTelemetry(name, config)}

	var defaultMappingFunc MappingFunc = m.ProcessMapping
	for _, child := range commonChildren {
		defaultMappingFunc = child.GenMappingFunc(defaultMappingFunc)
	}

	res := &MappingParentLogic{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		zplusChild:        defaultMappingFunc,
		plutusChild:       defaultMappingFunc,
		adxChild:          defaultMappingFunc,
		defaultChild:      defaultMappingFunc,
	}
	res.MappingFunc = res.parent

	return res, nil
}

func (m *MappingParentLogic) parent(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	switch requestCtx.GetBizContext().Pandora.(type) {
	case *zplusContext.Context:
		return m.zplusChild(ctx, requestCtx, user, items)
	case *plutusContext.Context:
		return m.plutusChild(ctx, requestCtx, user, items)
	case *adxContext.Context:
		return m.adxChild(ctx, requestCtx, user, items)
	}

	return m.defaultChild(ctx, requestCtx, user, items)
}
