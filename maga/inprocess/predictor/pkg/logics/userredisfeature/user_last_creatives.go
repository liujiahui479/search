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

type UserLastCreatives struct {
	*model.FrameUserLogic
	redisClient redis.Client
	actionType  string
}

func NewUserLastCreatives(name string, config map[string]string, redisClient redis.Client, actionType string) *UserLastCreatives {
	l := &UserLastCreatives{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
		actionType:     actionType,
	}
	l.UserFunc = l.getFeature
	return l
}

func (r *UserLastCreatives) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberID(ctx, user)
	if memberID == nil {
		return nil
	}
	memberIDKey := r.actionType + strconv.FormatInt(*memberID, 10)
	res, err := r.redisClient.Get(ctx, memberIDKey).Bytes()
	if err == nil {
		userLastCreatives := ad.UserLastCreatives{}
		err = proto.Unmarshal(res, &userLastCreatives)
		if err == nil {
			util.SetUserLastCreatives(ctx, user, &userLastCreatives, r.actionType)
		}
	}
	return nil
}
