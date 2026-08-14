package userredisfeature

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type UeFeed struct {
	*model.FrameUserLogic
	redisClient redis.Client
}

func NewUeFeed(name string, config map[string]string, redisClient redis.Client) *UeFeed {
	l := &UeFeed{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
	}
	l.UserFunc = l.getFeature
	return l
}

//nolint:nilerr
func (r *UeFeed) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberID(ctx, user)
	if memberID == nil {
		return nil
	}
	key := fmt.Sprintf("%d", *memberID)
	result, err := r.redisClient.Get(ctx, key).Result()
	if err != nil {
		return nil
	}
	embedding := make([]float32, 0, 500)
	for _, v1 := range strings.Split(result, ",") {
		v2, err := strconv.ParseFloat(v1, 64)
		if err != nil {
			return nil
		}
		embedding = append(embedding, float32(v2))
	}
	util.SetUeFeed(ctx, user, embedding)
	return nil
}
