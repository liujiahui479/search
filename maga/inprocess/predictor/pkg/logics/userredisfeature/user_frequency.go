package userredisfeature

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type UserFrequency struct {
	*model.FrameUserLogic
	redisClient redis.Client
}

func NewUserFrequency(name string, config map[string]string, redisClient redis.Client) *UserFrequency {
	l := &UserFrequency{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
	}
	l.UserFunc = l.getFeature
	return l
}

func (r *UserFrequency) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberID(ctx, user)
	if memberID == nil {
		return nil
	}
	memberIDKey := "f_" + strconv.FormatInt(*memberID, 10)
	res, err := r.redisClient.Get(ctx, memberIDKey).Bytes()
	if err == nil {
		memberInfo := ad.MemberInfo{}
		err = proto.Unmarshal(res, &memberInfo)
		if err == nil {
			util.SetUserFrequency(ctx, user, memberInfo.GetUserFrequency())
		}
	}
	return nil
}
