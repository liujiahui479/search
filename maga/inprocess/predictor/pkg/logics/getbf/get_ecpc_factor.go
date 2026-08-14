package getbf

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/box/statsd"
)

const (
	DefaultEcpcFactor = 1.0
	keyAvgModelCvr    = "avg_model_dcvr"
)

type GetEcpcFactor struct {
	*model.FrameMappingLogic
	redisClient redis.Client
}

func NewGetEcpcFactor(name string, config map[string]string, redisClient redis.Client) *GetEcpcFactor {
	l := &GetEcpcFactor{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *GetEcpcFactor) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	keyFormat := "ad-ecpc-factor-offline:%s:-1:%d"
	keyList := make([]string, 0, len(items))
	oneDayAgo := time.Now().AddDate(0, 0, -1)
	date := oneDayAgo.Format("2006-01-02")
	for _, item := range items {
		adID := util.GetAdID(ctx, item)
		key := fmt.Sprintf(keyFormat, date, adID)
		keyList = append(keyList, key)
	}
	statsd.RecordTime("plutus-predictor.getecpcfactor.size", int64(len(keyList)))
	statsd.Increment("plutus-predictor.getecpcfactor.effect-ecpc-factor")

	pipe := m.redisClient.Pipeline()
	cmds := make([]*redis.StringStringMapCmd, len(keyList))
	for i, key := range keyList {
		cmds[i] = pipe.HGetAll(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Warnf(ctx, "plutus-predictor.getecpcfactor.pipeline_error    %v", err)
	}

	for index := range cmds {
		ecpcFactor := float32(DefaultEcpcFactor)
		hashData, err := cmds[index].Result()
		if err == nil && len(hashData) > 0 {
			if factorStr, found := hashData[keyAvgModelCvr]; found {
				ecpcFactor2, err := strconv.ParseFloat(factorStr, 64)
				if err == nil {
					ecpcFactor = float32(ecpcFactor2)
				} else {
					log.Warnf(ctx, "plutus-predictor.getecpcfactor.parse_error    %v    %v    %v", err, factorStr, keyList[index])
				}
			}
		}
		util.SetEcpcFactor(ctx, items[index], ecpcFactor)
	}
	return nil
}
