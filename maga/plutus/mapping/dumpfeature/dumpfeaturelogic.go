package dumpfeature

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/requestmodel"
)

type DumpFeatureLogic struct {
	RedisClient   redis.Client `inject:"redisClient"`
	ExpireSeconds int          `inject:"expire_seconds"`
}

func (r *DumpFeatureLogic) Load(ctx context.Context, name string, config map[string]string) error {
	return nil
}

func (r *DumpFeatureLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	dumpItems := r.BuildDumpItems(ctx, requestCtx, user, items)
	if len(dumpItems) == 0 {
		return nil
	}

	var ctxFeatureByte, userFeatureByte []byte

	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Feature != nil {
		ctxFeatureByte, _ = proto.Marshal(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Feature)
	}

	if plutusUser.PlutusUser(user.GetBizUser().Pandora).Feature != nil {
		userFeatureByte, _ = proto.Marshal(plutusUser.PlutusUser(user.GetBizUser().Pandora).Feature)
	}

	redisKey := fmt.Sprintf("plutus:feature:%s", requestCtx.GetBizContext().PVID)
	_, err := r.RedisClient.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.HMSet(ctx, redisKey, "ct", ctxFeatureByte, "zm", userFeatureByte)

		const batchSize = 10
		for i := 0; i < len(dumpItems); i += batchSize {
			end := i + batchSize
			if end > len(dumpItems) {
				end = len(dumpItems)
			}
			batch := dumpItems[i:end]
			args := make([]interface{}, 0, len(batch)*4)
			for _, item := range batch {
				cid := r.getCreativeIDString(item)
				itemFeature := plutusItem.PlutusItem(item.GetBizItem().Pandora).Feature
				if itemFeature == nil {
					continue
				}
				itemFeatureByte, _ := proto.Marshal(itemFeature)
				if itemFeature != nil {
					args = append(args, "zp"+cid, itemFeatureByte)
				}
			}
			if len(args) > 0 {
				pipe.HMSet(ctx, redisKey, args...)
			}
		}

		pipe.Expire(ctx, redisKey, time.Duration(r.ExpireSeconds)*time.Second)
		return nil
	})
	if err != nil {
		log.Errorf(ctx, "dump feature pipeline error: %v", err)
		return err
	}

	return nil
}

func (r *DumpFeatureLogic) BuildDumpItems(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) []*model.FrameItem {
	requestmodel.LogQuickAppItemNum(len(items), requestCtx, "dumpfeature")
	return items
}

func (r *DumpFeatureLogic) getCreativeIDString(item *model.FrameItem) string {
	creativeID := item.GetBizItem().CreativeID
	return strconv.FormatInt(creativeID, 10)
}
