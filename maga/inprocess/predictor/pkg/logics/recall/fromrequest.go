package recall

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
)

type FromContext struct {
	*model.FrameGetListLogic
	redisClient redis.Client
}

func NewRecallFromContext(name string, config map[string]string, redisClient redis.Client) *FromContext {
	l := &FromContext{
		FrameGetListLogic: model.FrameNewGetListLogic(name, config),
		redisClient:       redisClient,
	}
	l.GetListFunc = l.recall
	l.BizNodeType = "recall"
	return l
}

//nolint:errcheck
func (r *FromContext) recall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	gf := util.GetGF(ctx, requestCtx)
	items, ok := user.DataMap().GetMap(ctx, "items")
	if !ok {
		return nil, errors.New("invalid items")
	}
	items2 := items.([]*model.FrameItem)

	gf.EachCount(int64(len(items2)), "plutus-predictor.recall.fromrequest")

	return items2, nil
}
