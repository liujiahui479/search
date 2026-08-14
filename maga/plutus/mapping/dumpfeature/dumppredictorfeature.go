package dumpfeature

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"github.com/gogo/protobuf/proto"
)

const fullCommandLogSampleBase = 10000

type DumpFeature struct {
	RedisClient redis.Client `inject:"redisClient"`
}

func (m *DumpFeature) getRedisNewExpireTime() int {
	expireTime := config.GetInt("effect_redis_expire", 30)
	if expireTime > 0 {
		return expireTime
	}
	return 180
}

//nolint:contextcheck
func (m *DumpFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	open := config.GetString("open_dump_feature", "0")
	if open == "0" {
		return nil
	}

	memberField := "mm"
	zplusMemberField := "zm"
	contextField := "ct"
	zoneID := requestCtx.GetBizContext().ZoneID

	ctx = context.Background()
	requestID := requestCtx.GetCommonContext().RequestId()
	predictorContext := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	predictorUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)

	commands, err := m.RedisClient.Pipelined(ctx, func(p redis.Pipeliner) error {
		var memberInfoBytes []byte
		if predictorUser.ZhihuMemberInfo != nil {
			memberInfoBytes, _ = proto.Marshal(predictorUser.ZhihuMemberInfo)
		}
		var userInfoBytes []byte
		if predictorUser.ZhihuFeature != nil {
			userInfoBytes, _ = proto.Marshal(predictorUser.ZhihuFeature)
		}
		var contextInfoBytes []byte
		if predictorContext.ZhihuFeature != nil && predictorContext.ZhihuFeature.AdContext != nil {
			contextInfoBytes, _ = proto.Marshal(predictorContext.ZhihuFeature.AdContext)
		}

		if len(memberInfoBytes) > 0 {
			p.HSet(ctx, requestID, memberField, memberInfoBytes)
		}
		if len(userInfoBytes) > 0 {
			p.HSet(ctx, requestID, zplusMemberField, userInfoBytes)
		}
		if len(contextInfoBytes) > 0 {
			p.HSet(ctx, requestID, contextField, contextInfoBytes)
		}

		dumpNumber := config.GetInt("dump_number", 2000)
		dumpNumberPageSize := config.GetInt("dump_number_pagesize", 50)

		items2 := make([]*model.FrameItem, 0, len(items))
		items2 = append(items2, items...)

		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.dumpfeature.%d.alllen", zoneID), float64(len(items2)))
		if len(items2) > dumpNumber {
			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.dumpfeature.%d.morethanlen", zoneID), float64(len(items2)-dumpNumber))
			items2 = items2[:dumpNumber]
		}

		pairs := make([]interface{}, 0, 16)
		for _, item := range items2 {
			creativeIDString := strconv.FormatInt(item.GetBizItem().CreativeID, 10)
			predictorItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			var creativeInfoBytes []byte
			if predictorItem.ZhihuCreativeFeature != nil {
				creativeInfoBytes, _ = proto.Marshal(predictorItem.ZhihuCreativeFeature)
			}
			var contentInfoBytes []byte
			if predictorItem.ZhihuContentFeature != nil {
				contentInfoBytes, _ = proto.Marshal(predictorItem.ZhihuContentFeature)
			}
			if len(creativeInfoBytes) > 0 {
				pairs = append(pairs, creativeIDString, creativeInfoBytes)
			}
			if len(contentInfoBytes) > 0 {
				pairs = append(pairs, "zp"+creativeIDString, contentInfoBytes)
			}
		}

		batchItems := dumpNumberPageSize
		const elemsPerItem = 4
		for start := 0; start < len(pairs); start += batchItems * elemsPerItem {
			end := start + batchItems*elemsPerItem
			if end > len(pairs) {
				end = len(pairs)
			}
			p.HMSet(ctx, requestID, pairs[start:end]...)
		}
		p.Expire(ctx, requestID, time.Second*time.Duration(m.getRedisNewExpireTime()))

		return nil
	})
	if err != nil {
		if rand.Intn(fullCommandLogSampleBase) == 0 {
			for index, command := range commands {
				log.Errorf(ctx, "DumpFeature Pipelined full command: request_id=%s, index=%d, command=%q",
					requestID, index, command.String())
			}
		}
		return err
	}

	return nil
}
