package rta

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type RtaRedisLogLogic struct {
	*mapping.Paginator

	RedisClient redis.Client `inject:"redis"`
}

func (p *RtaRedisLogLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.log
	return p, nil
}

func (p *RtaRedisLogLogic) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	tokenItems := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenItems
	if tokenItems == nil {
		return items, nil
	}

	tokenResults := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenResults
	rtaFreq := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RTAFreq
	write := false
	for _, tokenItem := range tokenItems {
		var tokenResult *plutusContext.RtaResult
		if tokenResults != nil {
			tokenResult = tokenResults[tokenItem.Info.Token]
		}

		if p.constructRedisData(requestCtx, tokenItem, tokenResult, rtaFreq) && !write {
			write = true
		}
	}

	if write {
		if err := p.RedisClient.SetEX(ctx, RTARedisKeyPrefix+plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID, rtaFreq.ToRedisValue(), redisKeyTTL).Err(); err != nil {
			log.Errorf(ctx, "rta: write redis[%s]", err.Error())
		}
	}

	return items, nil
}

func (p *RtaRedisLogLogic) constructRedisData(requestCtx *model.FrameRequestContext, tokenItem *plutusContext.TokenItem, tokenResult *plutusContext.RtaResult, rtaFreq *plutusContext.RTAFrequency) bool {
	if tokenResult == nil || rtaFreq == nil {
		return false
	}
	var hour string
	var timestamp int64
	if tokenResult.Code == plutusContext.ResponseCodeNone {
		timestamp = requestCtx.GetBizContext().Timestamp.Unix()
	}
	if tokenItem.Info.Frequency > 0 {
		hour = requestCtx.GetBizContext().Timestamp.Format("2006010215")
	}

	if hour != "" || timestamp != 0 {
		rtaFreq.SetTokenData(tokenItem.Info.Token, hour, timestamp)
		return true
	}
	return false
}
