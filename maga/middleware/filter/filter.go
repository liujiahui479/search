package filter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/filter/common"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/filter/plutus"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/filter/zplus"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type FilterChild interface {
	GenFilterFunc(next FilterFunc) FilterFunc
}

type FilterFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)

type FilterParentLogic struct {
	*model.FrameFilterLogic
	zplusChild   FilterFunc
	plutusChild  FilterFunc
	adxChild     FilterFunc
	defaultChild FilterFunc
}

func NewFilterParentLogic(name string, config map[string]string, process any) (any, error) {
	var c maga.Filter = process.(maga.Filter)

	commonChildren := []FilterChild{common.NewTelemetryFilter(name, config), common.NewLogger(name)}

	zplusChildren := []FilterChild{zplus.NewTelemetryFilter(name, config), zplus.NewTracer(name, config)}
	zplusChildren = append(zplusChildren, commonChildren...)

	plutusChildren := []FilterChild{plutus.NewTelemetryFilter(name, config)}

	var zplusFinalFilterFunc FilterFunc = c.ProcessFilter
	for _, child := range zplusChildren {
		zplusFinalFilterFunc = child.GenFilterFunc(zplusFinalFilterFunc)
	}

	var plutusFinalFilterFunc FilterFunc = c.ProcessFilter
	for _, child := range plutusChildren {
		plutusFinalFilterFunc = child.GenFilterFunc(plutusFinalFilterFunc)
	}

	var defaultFinalFilterFunc FilterFunc = c.ProcessFilter
	for _, child := range commonChildren {
		defaultFinalFilterFunc = child.GenFilterFunc(defaultFinalFilterFunc)
	}

	res := &FilterParentLogic{
		FrameFilterLogic: model.NewFrameFilterLogic(name, config),
		zplusChild:       zplusFinalFilterFunc,
		plutusChild:      plutusFinalFilterFunc,
		adxChild:         defaultFinalFilterFunc,
		defaultChild:     defaultFinalFilterFunc,
	}
	res.FilterFunc = res.parent

	return res, nil
}

func (r *FilterParentLogic) parent(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	switch requestCtx.GetBizContext().Pandora.(type) {
	case *zplusContext.Context:
		return r.zplusChild(ctx, requestCtx, user, items)
	case *plutusContext.Context:
		return r.plutusChild(ctx, requestCtx, user, items)
	case *adxContext.Context:
		return r.adxChild(ctx, requestCtx, user, items)
	}

	return r.defaultChild(ctx, requestCtx, user, items)
}
