package plutus

import (
	"context"
	"fmt"
	"slices"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

// @TYPE: recall
type RecallPlutus struct {
	*recall.TelemetryRecall

	UpstreamIndex         int                                            `inject:"upstream_index"`
	PlutusService         assigner_engine_thrift.AssignerAdengineService `inject:"rpc_plutus"`
	PlutusServiceSSP      assigner_engine_thrift.AssignerAdengineService `inject:"rpc_plutus_ssp"`
	PlutusServiceDeliver  assigner_engine_thrift.AssignerAdengineService `inject:"rpc_plutus_deliver"`
	ZhihuLiteSupportZones *[]int64
}

func (r *RecallPlutus) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryRecall = recall.NewTelemetry(name, config)
	r.TelemetryRecallFunc = r.Recall

	if err := apollo.Monitoring("application", "zhihulite_support_plutus_zones", apollo.ParseAsJSON[[]int64], &r.ZhihuLiteSupportZones); err != nil {
		log.Errorf(context.Background(), "RecallPlutus monitoring zhihulite_support_plutus_zones: %s", err)
	}

	return r, nil
}
func (r *RecallPlutus) Recall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {

	if reqContext.GetBizContext().AppType == modelContext.APPTypeLite && !slices.Contains(*r.ZhihuLiteSupportZones, reqContext.GetBizContext().ZoneID) {
		return nil, nil
	}
	bizContext := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if adxCtx.IsAdQuantity {
		return nil, nil
	}
	if len(adxCtx.Upstreams) == 0 || r.UpstreamIndex >= len(adxCtx.Upstreams) {
		return nil, nil
	}
	upstreams := adxCtx.Upstreams[r.UpstreamIndex]

	if !slices.Contains(upstreams, adxorder.UpstreamPlutus) {
		return nil, nil
	}
	if !r.preCheck(user, adxCtx.ZhihuAdZone) {
		return nil, nil
	}
	return r.getAds(ctx, reqContext, user)
}

func (r *RecallPlutus) client(reqContext *model.FrameRequestContext) assigner_engine_thrift.AssignerAdengineService {
	switch reqContext.GetBizContext().ZoneID {
	case zone.AdZoneNuwa:
		return r.PlutusServiceDeliver
	case zone.AdZoneZhiMengFeed:
		return r.PlutusServiceSSP
	}
	return r.PlutusService
}

func (r *RecallPlutus) getAds(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	ctx, cancel := context.WithTimeout(ctx, r.getTimeout(reqContext.GetBizContext().ZoneID))
	defer cancel()
	startTime := time.Now()
	zoneID := reqContext.GetBizContext().ZoneID
	defer func() {
		statsd.Timing(fmt.Sprintf(adxModel.RecallTimingMetricsBucket, adxModel.BucketPlutus, zoneID), time.Since(startTime))
	}()
	statsd.Increment(fmt.Sprintf(adxModel.RecallCountMetricsBucket, adxModel.BucketPlutus, zoneID))
	requestParam := r.buildRequestParam(reqContext, user)
	response, err := r.client(reqContext).GetAds(ctx, requestParam)
	if err != nil {
		statsd.Increment(fmt.Sprintf(adxModel.RecallTimeoutMetricsBucket, adxModel.BucketPlutus, reqContext.GetBizContext().ZoneID))
		return nil, nil
	}
	if reqContext.GetBizContext().IsDebug {
		log.Warnf(ctx, "[DebugInfo] Plutus Request:%s", json.StructureToJSONString(requestParam))
		log.Warnf(ctx, "[DebugInfo] Plutus Response:%s", json.StructureToJSONString(response))
	}

	adxCtx := adxContext.AdxContext(reqContext.GetBizContext().Pandora)
	items, bottomItems := r.response(ctx, reqContext, response)
	if len(bottomItems) > 0 {
		adxCtx.PlutusBottom = bottomItems
	}
	if len(items) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverMetricsBucket, adxModel.BucketPlutus, zoneID))
	}
	return items, nil
}

func (r *RecallPlutus) preCheck(user *model.FrameUser, zhihuAdZone *zhihuadzone.ZhiHuAdZone) bool {

	if user.GetBizUser().VIPType != nil && *user.GetBizUser().VIPType == modelUser.VIPTypeSVIP {
		return false
	}

	if !zhihuAdZone.BreqPlutus {
		return false
	}
	return true
}
