package usereffectseq

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
)

type UserEffectSeq struct {
	*model.FrameUserLogic
	redisClient redis.Client
}

func NewUserEffectSeq(name string, config map[string]string, redisClient redis.Client) *UserEffectSeq {
	l := &UserEffectSeq{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
	}
	l.UserFunc = l.getFeature
	return l
}

//nolint:nilerr
func (r *UserEffectSeq) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberIDInt64(ctx, user)
	if memberID == 0 {
		return nil
	}
	key := fmt.Sprintf("ad-eff-seq:%d", memberID)
	viewList, err := r.redisClient.ZRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil
	}
	requestCtx.DataMap().SetMap(ctx, util.UserEffectSeq, viewList)
	return nil
}
