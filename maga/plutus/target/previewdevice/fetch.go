package previewdevice

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/spf13/cast"
)

// @TYPE: user
type PreviewDeviceFetch struct {
	RedisClient redis.Client `inject:"redis"`
}

func (pdf *PreviewDeviceFetch) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid {
		return nil
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneNuwa {
		return nil
	}

	keys := getKeys(user)
	if len(keys) == 0 {
		return nil
	}

	rst, e := pdf.RedisClient.MGet(ctx, keys...).Result()
	if e != nil {
		if !errors.Is(e, redis.Nil) {
			log.Errorf(ctx, "preview device store error %s", e.Error())
		}
		return nil
	}

	for _, id := range rst {
		if cast.ToInt64(id) > 0 {
			plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.PreviewUser = true
			break
		}
	}

	return nil
}
