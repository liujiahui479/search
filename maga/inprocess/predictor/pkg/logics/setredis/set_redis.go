package setredis

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type SetRedis struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewSetRedis(name string, config map[string]string, redisClient redis.Client) *SetRedis {
	l := &SetRedis{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}

	l.MappingFunc = l.getItemFeature
	return l
}

func (r *SetRedis) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 {
		return nil
	}

	kv := make(map[string]string, len(items))
	for _, item := range items {
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		productName := util.GetProductNameString(ctx, item)
		if productUID == 0 || productName == "" {
			continue
		}
		kv[fmt.Sprintf("pppproduct_id_%d", productUID)] = productName
	}

	if len(kv) == 0 {
		return nil
	}

	r.redisClient.MSet(ctx, kv)
	return nil
}
