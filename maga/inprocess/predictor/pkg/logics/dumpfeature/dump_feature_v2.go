package dumpfeature

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/gogo/protobuf/proto"
)

type DumpFeatureV2 struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewDumpFeatureV2(name string, config map[string]string, redisClient redis.Client) *DumpFeatureV2 {
	l := &DumpFeatureV2{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *DumpFeatureV2) getRedisNewExpireSecond() int {
	expireTime := config.GetInt("effect_league_redis_expire", 7200)
	if expireTime > 0 {
		return expireTime
	}
	return 180
}

//nolint:contextcheck
func (m *DumpFeatureV2) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	open := config.GetString("effect_league_open_dump_feature", "0")
	if open == "0" {
		return nil
	}

	zplusMemberField := "zm"
	contextField := "ct"

	zoneID := util.GetZonIDInt32(ctx, requestCtx)

	userdebug := false
	itemdebug := false

	ctx = context.Background()
	requestID := requestCtx.GetCommonContext().RequestId()

	userfeatureOrigin := &feature.UserInfo{}
	userFeature1, ok := user.DataMap().GetMap(ctx, plutusModel.Feature)
	if ok {
		userFeature2, ok := userFeature1.(*feature.UserInfo)
		if ok && userFeature2 != nil {
			userfeatureOrigin = userFeature2
		} else {
			log.Errorf(ctx, "userFeature2  error")
		}
	} else {
		log.Errorf(ctx, "userFeature1  error")
	}
	userFeatureDump := &feature.UserInfo{
		EffectLeagueUser: userfeatureOrigin.EffectLeagueUser,
	}
	userFeatureDumpBytes, _ := proto.Marshal(userFeatureDump)

	contextInfoOrigin := &feature.ContextInfo{}
	contextInfoOrigin1, ok := requestCtx.DataMap().GetMap(ctx, plutusModel.Feature)
	if ok {
		contextInfoOrigin2, ok := contextInfoOrigin1.(*feature.ContextInfo)
		if ok && contextInfoOrigin2 != nil {
			contextInfoOrigin = contextInfoOrigin2
		} else {
			log.Errorf(ctx, "contextInfoOrigin2  error")
		}
	} else {
		log.Errorf(ctx, "contextInfoOrigin1  error")
	}
	contextInfoDump := &feature.ContextInfo{
		EffectLeagueContext: contextInfoOrigin.EffectLeagueContext,
	}
	contextInfoDumpBytes, _ := proto.Marshal(contextInfoDump)

	_, err := m.redisClient.Pipelined(ctx, func(p redis.Pipeliner) error {

		p.HSet(ctx, requestID, zplusMemberField, userFeatureDumpBytes)
		p.HSet(ctx, requestID, contextField, contextInfoDumpBytes)

		if userdebug {
			userInfo := userFeatureDump
			{
				j, _ := json.Marshal(userInfo.GetTagCoreInfo())
				log.Errorf(context.Background(), "DDDDD_GetTagCoreInfo %v %v\n", requestID, string(j))

				j, _ = json.Marshal(userInfo.GetAction())
				log.Errorf(context.Background(), "DDDDD_GetAction %v %v\n", requestID, string(j))

				j, _ = json.Marshal(userInfo.GetAi())
				log.Errorf(context.Background(), "DDDDD_GetAi %v %v\n", requestID, string(j))

				j, _ = json.Marshal(userInfo.GetMember())
				log.Errorf(context.Background(), "DDDDD_GetMember %v %v\n", requestID, string(j))

				j, _ = json.Marshal(userInfo.GetCreatorInfo())
				log.Errorf(context.Background(), "DDDDD_GetCreatorInfo %v %v\n", requestID, string(j))

				j, _ = json.Marshal(userInfo.GetEffectLeagueUser())
				log.Errorf(context.Background(), "DDDDD_GetEffectLeagueUser %v %v\n", requestID, string(j))
			}

			contextInfo := contextInfoDump
			if contextInfo.EffectLeagueContext != nil {
				contextInfoJSON, _ := json.Marshal(contextInfo.EffectLeagueContext)
				log.Errorf(context.Background(), "DDDDD_context %v %v\n", requestID, string(contextInfoJSON))
			}
		}

		items2 := make([]*model.FrameItem, 0, len(items))
		items2 = append(items2, items...)
		sort.Slice(items2, func(i, j int) bool {
			v1 := util.GetEcpm(ctx, items2[i])
			v2 := util.GetEcpm(ctx, items2[j])
			return v1 > v2
		})
		dumpNumber := config.GetInt("effect_league_dump_number", 2000)

		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.dumpfeaturev2.%d.alllen", zoneID), float64(len(items2)))
		if len(items2) > dumpNumber {
			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.dumpfeaturev2.%d.morethanlen", zoneID), float64(len(items2)-dumpNumber))
			items2 = items2[:dumpNumber]
		}

		pairs := make([]interface{}, 0, 16)
		for _, item := range items2 {
			creativeIDString := util.GetCreativeIDString(ctx, item)
			creativeInfoBytes := util.GetCreativeInfoBytes(ctx, item)
			contentInfoBytes := util.GetContentInfoBytes(ctx, item)
			pairs = append(pairs,
				*creativeIDString, creativeInfoBytes,
				"zp"+*creativeIDString, contentInfoBytes,
			)
			if itemdebug {
				creativeInfo := util.GetCreativeInfo(ctx, item)
				contentInfo := util.GetContentInfo(ctx, item)
				creativeInfoJSON, _ := json.Marshal(&creativeInfo)
				contentInfoJSON, _ := json.Marshal(&contentInfo)
				log.Errorf(context.Background(), "DDDDD_creative %v %d %v\n", requestID, util.GetCreativeID(ctx, item), string(creativeInfoJSON))
				log.Errorf(context.Background(), "DDDDD_content_Info %v %d %v\n", requestID, util.GetCreativeID(ctx, item), string(contentInfoJSON))
			}
		}

		const batchItems = 10
		const elemsPerItem = 4
		for start := 0; start < len(pairs); start += batchItems * elemsPerItem {
			end := start + batchItems*elemsPerItem
			if end > len(pairs) {
				end = len(pairs)
			}
			p.HMSet(ctx, requestID, pairs[start:end]...)
		}
		p.Expire(ctx, requestID, time.Second*time.Duration(m.getRedisNewExpireSecond()))

		return nil
	})
	if err != nil {
		log.Errorf(ctx, "DumpFeature Pipelined error %v", err)
		return err
	}

	return nil
}
