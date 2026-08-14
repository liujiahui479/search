package usercore

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	ucrpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/usercore"
)

const userCoreTimeout = 30 * time.Millisecond

type UserCoreLogic struct {
	*target.Logger

	UserCoreService *ucrpc.RPCClient `inject:"userCoreProfile"`
}

func (u *UserCoreLogic) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = target.NewLogger(name, config)
	u.LogFunc = u.get
	return u, nil
}

func (u *UserCoreLogic) get(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	userID := plutusModel.GetMemberID(ctx, user)
	if userID <= 0 {
		return nil
	}

	userOb, err := u.UserCoreService.GetUserWithTimeout(ctx, userID, userCoreTimeout)
	if err != nil || user == nil {
		return nil
	}

	plutusModel.SetUserDMPPhoneNumber(ctx, user, userOb.PhoneNo)
	plutusModel.SetUserDMPRegisteredTime(ctx, user, userOb.RegisterAt)
	return nil
}
