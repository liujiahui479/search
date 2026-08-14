package animatestylefreq

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

type animateStyleFreqConfig struct {
	AdZoneIDs      []int64         `json:"ad_zone_ids"`
	DefaultMaxFreq int64           `json:"default_max_freq"`
	ZoneMaxFreq    map[int64]int64 `json:"zone_max_freq"`
}

const (
	fullRolloutStyleType = 3
	fallbackMaxFreq      = 6
)

// @TYPE: user
type AnimateStyleFreq struct {
	RDB        redis.Client `inject:"redis"`
	freqConfig *animateStyleFreqConfig
}

func (as *AnimateStyleFreq) Load(_ context.Context, _ string, _ map[string]string) error {
	if err := apollo.Monitoring("application", "animate_style_freq_config", apollo.ParseAsJSON[animateStyleFreqConfig], &as.freqConfig); err != nil {
		log.Fatalf(context.Background(), "animate_style_freq_config apollo init failed: %v", err)
	}
	return nil
}

func (as *AnimateStyleFreq) maxFreqForZone(zoneID int64) int64 {
	if as.freqConfig != nil {
		if v, ok := as.freqConfig.ZoneMaxFreq[zoneID]; ok {
			return v
		}
		if as.freqConfig.DefaultMaxFreq > 0 {
			return as.freqConfig.DefaultMaxFreq
		}
	}
	return fallbackMaxFreq
}

func (as *AnimateStyleFreq) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := user.MemberId()
	if memberID == 0 || as.freqConfig == nil || len(as.freqConfig.AdZoneIDs) == 0 {
		return nil
	}
	if requestCtx.GetBizContext().AppType != modelContext.APPTypeZhiHu {
		return nil
	}
	if !slices.Contains(as.freqConfig.AdZoneIDs, requestCtx.GetBizContext().ZoneID) {

		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ExpAnimateStyleType = 1
		return nil
	}

	pandora := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandora.ExpAnimateStyleType = fullRolloutStyleType

	redisKey := fmt.Sprintf("animate_style_freq:%s:%d:%d:%d", time.Now().Format("20060102"), memberID, fullRolloutStyleType, requestCtx.GetBizContext().ZoneID)
	count, err := as.RDB.Get(ctx, redisKey).Int64()
	if !errors.Is(err, redis.Nil) && err != nil {
		log.Errorf(ctx, "AnimateStyleFreq: failed to get freq from redis for memberID %d styleType %d: %v", memberID, fullRolloutStyleType, err)
		return nil
	}
	pandora.IsMaxAnimateStyleFreq = count >= as.maxFreqForZone(requestCtx.GetBizContext().ZoneID)
	return nil
}
