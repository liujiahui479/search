package user

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/middleware/user/common"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type UserChild interface {
	GenUserFunc(next UserFunc) UserFunc
}

type UserFunc = func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error

type NeedSignal interface {
	NeedSignal() bool
}

type UserParentLogic struct {
	*model.FrameUserLogic
	zplusChild   UserFunc
	plutusChild  UserFunc
	adxChild     UserFunc
	defaultChild UserFunc
}

func NewUserParentLogic(name string, config map[string]string, process any) (any, error) {
	var u maga.User = process.(maga.User)

	commonChildren := []UserChild{common.NewLogger(name), common.NewTelemetry(name, config)}

	var defaultUserFunc UserFunc = u.ProcessUser
	for _, child := range commonChildren {
		defaultUserFunc = child.GenUserFunc(defaultUserFunc)
	}

	res := &UserParentLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		zplusChild:     defaultUserFunc,
		plutusChild:    defaultUserFunc,
		adxChild:       defaultUserFunc,
		defaultChild:   defaultUserFunc,
	}
	res.UserFunc = res.parent
	if signal, ok := process.(NeedSignal); ok && signal.NeedSignal() {
		res.SetNeedSignal(true)
	}

	return res, nil
}

func (u *UserParentLogic) parent(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	switch requestCtx.GetBizContext().Pandora.(type) {
	case *zplusContext.Context:
		return u.zplusChild(ctx, requestCtx, user)
	case *plutusContext.Context:
		return u.plutusChild(ctx, requestCtx, user)
	case *adxContext.Context:
		return u.adxChild(ctx, requestCtx, user)
	}

	return u.defaultChild(ctx, requestCtx, user)
}
