package mau

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
)

// @TYPE: filter
type MAU struct {
	*telemetry.TelemetryFilter

	MaxDoing    int32                                          `config:"max_doing"`
	MAURedis    redis.Client                                   `inject:"mau_redis"`
	LocalServer assigner_engine_thrift.AssignerAdengineService `inject:"rpc_plutus"`
	doing       atomic.Int32
}

func (mu *MAU) InitLogic(name string, config map[string]string) (any, error) {
	mu.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	mu.TelemetryFunc = mu.filter

	if !plutusModel.InDebugContainer() {
		go mu.do()
	}

	return mu, nil
}

func (mu *MAU) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneMAU, modelZone.AdZoneNuwa:
		return nil, nil
	}
	return items, nil
}

func (mu *MAU) do() {
	tiker := time.NewTicker(time.Second)
	for now := range tiker.C {
		mu.secondDo(now)
	}
	tiker.Stop()
}

func (mu *MAU) secondDo(timestamp time.Time) {
	if mu.doing.Load() >= mu.MaxDoing {
		statsd.Increment(fmt.Sprintf(mauProcessBucket, "task_limit"))
		return
	}
	mu.doing.Add(1)

	go func() {
		reqs := NewHandler(timestamp, mu.MAURedis).Request()
		for _, req := range reqs {
			mu.LocalServer.GetAds(context.Background(), req)
		}
		mu.doing.Add(-1)
	}()
}
