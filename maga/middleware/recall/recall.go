package recall

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/recall/common"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type RecallChild interface {
	GenRecallFunc(next RecallFunc) RecallFunc
}

type RecallFunc = func(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)

type RecallParentLogic struct {
	*model.FrameGetListLogic
	zplusChild   RecallFunc
	plutusChild  RecallFunc
	adxChild     RecallFunc
	defaultChild RecallFunc
}

func NewRecallParentLogic(name string, config map[string]string, process any) (any, error) {
	var c maga.Recall = process.(maga.Recall)

	commonChildren := []RecallChild{common.NewLogger(name), common.NewTelemetry(name, config)}

	var defaultRecallFunc RecallFunc = c.ProcessRecall
	for _, child := range commonChildren {
		defaultRecallFunc = child.GenRecallFunc(defaultRecallFunc)
	}

	res := &RecallParentLogic{
		FrameGetListLogic: model.FrameNewGetListLogic(name, config),
		zplusChild:        defaultRecallFunc,
		plutusChild:       defaultRecallFunc,
		adxChild:          defaultRecallFunc,
		defaultChild:      defaultRecallFunc,
	}
	res.GetListFunc = res.parent

	return res, nil
}

func (r *RecallParentLogic) parent(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	switch reqContext.GetBizContext().Pandora.(type) {
	case *zplusContext.Context:
		return r.zplusChild(ctx, reqContext, user)
	case *plutusContext.Context:
		return r.plutusChild(ctx, reqContext, user)
	case *adxContext.Context:
		return r.adxChild(ctx, reqContext, user)
	}

	return r.defaultChild(ctx, reqContext, user)
}
