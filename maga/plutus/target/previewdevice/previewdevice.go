package previewdevice

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	redisKeyPrex = "preview_id:"
	redisKeyTTL  = time.Hour * 24 * 7
)

type PreviewDeviceLogic struct {
	RedisClient redis.Client `inject:"redis"`
}

func (l *PreviewDeviceLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().Preview == nil {
		return nil
	}
	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid {
		return nil
	}
	keys := getKeys(user)
	for _, key := range keys {
		if e := l.RedisClient.SetEX(ctx, key, requestCtx.GetBizContext().Preview.CreativeID, redisKeyTTL).Err(); e != nil {
			log.Errorf(ctx, "preview device store error %s", e.Error())
		}
	}
	return nil
}

func getKeys(user *model.FrameUser) []string {
	if user.GetBizUser().DeviceInfo == nil {
		return nil
	}

	keys := make([]string, 0, 3)
	if user.GetBizUser().DeviceInfo.IMEI != "" {
		keys = append(keys, redisKeyPrex+user.GetBizUser().DeviceInfo.IMEI)
	}
	if user.GetBizUser().DeviceInfo.OAID != "" {
		keys = append(keys, redisKeyPrex+user.GetBizUser().DeviceInfo.OAID)
	}
	if user.GetBizUser().DeviceInfo.AndroidID != "" {
		keys = append(keys, redisKeyPrex+user.GetBizUser().DeviceInfo.AndroidID)
	}
	return keys
}
