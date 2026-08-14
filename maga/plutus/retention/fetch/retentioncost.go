package fetch

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"github.com/spf13/cast"
)

type RetentionCost struct {
	Redis    redis.Client       `inject:"redis"`
	XGConfig *xgconfig.XGConfig `inject:"xg_config"`
}

func (rc *RetentionCost) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK {
		return nil
	}
	rtConfig := rc.XGConfig.DRetentionConfig()
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	uuidCost := make(map[int64]float64, len(rtConfig))

	rc.getUUID(pandoraCtx.RetentionData.Install1, uuidCost, rtConfig)
	rc.getUUID(pandoraCtx.RetentionData.Install3, uuidCost, rtConfig)
	rc.getUUID(pandoraCtx.RetentionData.Install7, uuidCost, rtConfig)
	rc.getUUID(pandoraCtx.RetentionData.Launch1, uuidCost, rtConfig)
	rc.getUUID(pandoraCtx.RetentionData.Launch3, uuidCost, rtConfig)
	rc.getUUID(pandoraCtx.RetentionData.Launch7, uuidCost, rtConfig)

	if len(uuidCost) == 0 {
		return nil
	}
	if err := rc.getCost(ctx, requestCtx, uuidCost); err != nil {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK = true
		return err
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.Cost = uuidCost
	for uuid := range uuidCost {
		statsd.Increment(fmt.Sprintf("plutus-adserver-service.retention.uuid.%d.%s.count", uuid, "recall_uuid"))
	}
	return nil
}

func (rc *RetentionCost) getUUID(uuids []string, uuidCost map[int64]float64, rtConfig map[int64]*xgconfig.DRetentionConfig) {
	for _, uuid := range uuids {
		uuidInt, err := strconv.ParseInt(uuid, 10, 64)
		if err != nil {
			continue
		}

		if _, ok := uuidCost[uuidInt]; ok {
			continue
		}

		if cfg, ok := rtConfig[uuidInt]; !ok || cfg.CostBearer == xgconfig.CostBearerCustomer {
			continue
		}

		uuidCost[uuidInt] = 0
	}
}

func (rc *RetentionCost) getCost(ctx context.Context, requestCtx *model.FrameRequestContext, uuidCost map[int64]float64) error {
	uuids := rc.uuids(uuidCost)
	keys := make([]string, 0, len(uuids))

	for _, uuid := range uuids {
		keys = append(keys, fmt.Sprintf("retention_cost:%s:%d", requestCtx.GetBizContext().Timestamp.Format("20060102"), uuid))
	}
	result, err := rc.Redis.MGet(ctx, keys...).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Errorf(ctx, "retention cost get from redis error: %s", err.Error())
		}
		return err
	}
	if len(result) != len(keys) {
		return errors.New("retention cost get from redis error")
	}
	for i := range keys {
		uuidCost[uuids[i]] = cast.ToFloat64(result[i])
	}
	return nil
}

func (rc *RetentionCost) uuids(uuids map[int64]float64) []int64 {
	rst := make([]int64, 0, len(uuids))
	for uuid := range uuids {
		rst = append(rst, uuid)
	}
	return rst
}
