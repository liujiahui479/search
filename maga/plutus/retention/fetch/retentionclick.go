package fetch

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type RetentionClick struct {
	Redis redis.Client `inject:"redis"`
}

func (rc *RetentionClick) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK {
		return nil
	}

	if user.GetBizUser().DeviceInfo == nil {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK = true
		return nil
	}

	if user.GetBizUser().DeviceInfo.OAID != "" && len(user.GetBizUser().DeviceInfo.CAIDs) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK = true
		return nil
	}

	var data map[int64]int64
	if user.GetBizUser().DeviceInfo.OAID != "" {
		data = rc.getFromRedis(ctx, requestCtx, user.GetBizUser().DeviceInfo.OAID)
	}

	if len(user.GetBizUser().DeviceInfo.CAIDs) > 0 {
		data = rc.getFromRedis(ctx, requestCtx, user.GetBizUser().DeviceInfo.CAIDs[0].String())
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.Click = data

	return nil
}

func (rc *RetentionClick) getFromRedis(ctx context.Context, requestCtx *model.FrameRequestContext, id string) map[int64]int64 {
	key := fmt.Sprintf("retention_click:%s:%s", requestCtx.GetBizContext().Timestamp.Format("20060102"), id)
	result, err := rc.Redis.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: strconv.FormatInt(requestCtx.GetBizContext().Timestamp.AddDate(0, 0, -1).Unix(), 10),
		Max: strconv.FormatInt(requestCtx.GetBizContext().Timestamp.Unix(), 10),
	}).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Errorf(ctx, "retention click get from redis error: %s", err.Error())
		}
		return nil
	}
	data := make(map[int64]int64, len(result))
	for _, val := range result {
		if idx := strings.Index(val, ":"); idx != -1 {
			uuid, err := strconv.ParseInt(val[:idx], 10, 64)
			if err != nil {
				log.Errorf(ctx, "retention click get from redis error: %s", err.Error())
				continue
			}
			data[uuid]++
		}
	}
	return data
}
