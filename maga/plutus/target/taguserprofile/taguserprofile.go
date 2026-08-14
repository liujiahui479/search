package taguserprofile

import (
	"context"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	tcrpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/tagcore"
)

const userProfileTimeout = 30 * time.Millisecond

type TagUserProfileLogic struct {
	*target.Logger

	TagUserProfileService *tcrpc.RPCClient `inject:"tagUserProfile"`
}

func (u *TagUserProfileLogic) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = target.NewLogger(name, config)
	u.LogFunc = u.get
	return u, nil
}

func (u *TagUserProfileLogic) get(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	userID := plutusModel.GetMemberID(ctx, user)
	if userID <= 0 {
		return nil
	}

	userProfile, err := u.TagUserProfileService.GetTagWithTimeout(ctx, userID, userProfileTimeout)
	if err != nil || userProfile == nil {
		log.Errorf(ctx, "tag userProfile get up by userID: %d error: %v", userID, err)
		return nil
	}

	user.GetBizUser().Age = userProfile.Age

	user.GetBizUser().Gender = modelUser.Gender(userProfile.Gender)

	plutusModel.SetUserTagCoreInterest(ctx, user, userProfile.FirstBayesInterests)

	return nil
}
