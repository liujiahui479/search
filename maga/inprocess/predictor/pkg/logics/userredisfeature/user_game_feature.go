package userredisfeature

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
)

type UserGameFeature struct {
	*model.FrameUserLogic
	redisClient redis.Client
	actionType  string
}

func NewUserGameFeature(name string, config map[string]string, redisClient redis.Client, actionType string) *UserGameFeature {
	l := &UserGameFeature{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
		actionType:     actionType,
	}
	l.UserFunc = l.getFeature
	return l
}

func (r *UserGameFeature) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberID(ctx, user)
	if memberID == nil {
		return nil
	}
	actionList := strings.Split(r.actionType, ",")
	for _, action := range actionList {
		memberIDKey := fmt.Sprintf("game_prefer_statistic_%d_%s", *memberID, action)
		res, err := r.redisClient.Get(ctx, memberIDKey).Result()
		if err != nil {
			return nil
		}
		actionNumList := strings.Split(res, "#")
		if len(actionNumList) != 4 {
			return nil
		}
		actionNum3d, err3d := strconv.ParseInt(actionNumList[0], 10, 64)
		if err3d != nil {
			continue
		}
		actionNum7d, err7d := strconv.ParseInt(actionNumList[1], 10, 64)
		if err7d != nil {
			continue
		}
		actionNum30d, err30d := strconv.ParseInt(actionNumList[2], 10, 64)
		if err30d != nil {
			continue
		}
		actionNum60d, err60d := strconv.ParseInt(actionNumList[3], 10, 64)
		if err60d != nil {
			continue
		}
		switch action {
		case "click":
			user.DataMap().SetInt32(ctx, util.UserGameClick3d, int32(actionNum3d))
			user.DataMap().SetInt32(ctx, util.UserGameClick7d, int32(actionNum7d))
			user.DataMap().SetInt32(ctx, util.UserGameClick30d, int32(actionNum30d))
			user.DataMap().SetInt32(ctx, util.UserGameClick60d, int32(actionNum60d))
		case "interaction":
			user.DataMap().SetInt32(ctx, util.UserGameInteraction3d, int32(actionNum3d))
			user.DataMap().SetInt32(ctx, util.UserGameInteraction7d, int32(actionNum7d))
			user.DataMap().SetInt32(ctx, util.UserGameInteraction30d, int32(actionNum30d))
			user.DataMap().SetInt32(ctx, util.UserGameInteraction60d, int32(actionNum60d))
		}
	}
	return nil
}
