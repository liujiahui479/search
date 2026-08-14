package fill

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type SetScoreAvg struct {
	*model.FrameMappingLogic
	redisClient redis.Client
	target      string
}

func NewSetScoreAvg(name string, config map[string]string, redisClient redis.Client, target string) *SetScoreAvg {
	l := &SetScoreAvg{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
		target:            target,
	}
	l.MappingFunc = l.Process
	return l
}

const ExpAvgCommand = `
-- 获取传入的参数
local key = KEYS[1]
local current_value = tonumber(ARGV[1])
local alpha = tonumber(ARGV[2])

-- 获取上一个 EMA 值
local prev_ema = tonumber(redis.call('GET', key))
if not prev_ema then
    -- 如果 key 不存在，将当前值作为初始 EMA 值
    prev_ema = current_value
end

-- 计算新的 EMA 值
local new_ema = alpha * current_value + (1 - alpha) * prev_ema

-- 更新 key 的值
redis.call('SET', key, new_ema)

return new_ema
`

func (m *SetScoreAvg) Process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	pipeline := m.redisClient.Pipeline()
	newCtx := context.Background()
	dup := make(map[string]struct{}, len(items)*2)
	for _, item := range items {
		costType, _ := item.GetInt32(ctx, util.CostType)
		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)
		if productUID == 0 {
			continue
		}
		if costType != util.BidTypeOCPM {
			continue
		}

		var score float64
		var key1 string
		var key2 string
		productZone := fmt.Sprintf("%d#%d", productUID, zoneID)

		switch m.target {
		case "ctr":
			pctr, ok := item.GetFloat64(ctx, util.Ocpm_pCTR)
			if !ok {
				continue
			}
			score = pctr
			key1 = "EffectClickScore_" + productZone
			key2 = "EffectClickCount_" + productZone
		case "pay":
			pay, ok := item.GetFloat64(ctx, util.PayNorm)
			if !ok {
				continue
			}
			score = pay
			key1 = "EffectPayScore_" + productZone
			key2 = "EffectPayCount_" + productZone
		}
		if _, ok := dup[key1]; ok {
			continue
		}
		dup[key1] = struct{}{}

		pipeline.Eval(newCtx, ExpAvgCommand, []string{key1}, score, 0.001)
		pipeline.Incr(newCtx, key2)
	}
	_, err := pipeline.Exec(newCtx)
	if err != nil {
		log.Errorf(newCtx, "SetScoreAvg %s redis pipeline error %s", m.target, err)
	}
	return nil
}
