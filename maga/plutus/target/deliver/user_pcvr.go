package deliver

import (
	"context"
	"errors"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/redis"
)

const (
	USER_PCVR_GUARD = 1.1
)

// @TYPE: user
type UserPCvrData struct {
	*target.Logger

	UserCvrRedis redis.Client `inject:"redis"`
}

func (uc *UserPCvrData) InitLogic(name string, config map[string]string) (any, error) {
	uc.Logger = target.NewLogger(name, config)
	uc.LogFunc = uc.get
	return uc, nil
}

func (uc *UserPCvrData) get(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.UserPCvr = USER_PCVR_GUARD
	if user.MemberId() == 0 {
		return nil
	}
	userId := strconv.FormatInt(user.MemberId(), 10)
	if userId == "" {
		return nil
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.UserPCvr = uc.getDataFromRedis(ctx, requestCtx, userId)
	return nil
}

func (uc *UserPCvrData) getDataFromRedis(ctx context.Context, requestCtx *model.FrameRequestContext, userId string) float64 {
	key := "effect_user_pctcvr_7:" + userId
	result, e := uc.UserCvrRedis.Get(ctx, key).Result()

	if e != nil && !errors.Is(e, redis.Nil) {
		return USER_PCVR_GUARD
	}
	if v, e := strconv.ParseFloat(result, 64); e == nil && v > 0 {
		return v
	}
	return USER_PCVR_GUARD
}
