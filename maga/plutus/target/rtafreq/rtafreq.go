package rtafreq

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const rtaRedisKeyPrefix = "rta:"

type RTAFreqLogic struct {
	*target.Logger

	Rdb redis.Client `inject:"redis"`
}

func (c *RTAFreqLogic) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.rta
	return c, nil
}

func (c *RTAFreqLogic) rta(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	if zone.IsNuwaFamily(requestCtx.GetBizContext().ZoneID) {
		return nil
	}
	deviceID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID
	if deviceID == "" {
		return nil
	}
	redisKey := rtaRedisKeyPrefix + deviceID
	bytes, e := c.Rdb.Get(ctx, redisKey).Bytes()
	if e != nil && !errors.Is(e, redis.Nil) {
		log.Errorf(ctx, "rta: redis by [%s] [%s]", redisKey, e.Error())
		return nil
	}
	if len(bytes) == 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RTAFreq = plutusContext.NewRTAFrequency(ctx, []byte{})
	} else {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RTAFreq = plutusContext.NewRTAFrequency(ctx, bytes)
	}
	return nil
}
