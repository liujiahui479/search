package glory

import (
	"context"
	"fmt"
	"slices"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

// @TYPE: recall
type RecallGlory struct {
	*recall.TelemetryRecall

	GloryFeedService assigner_engine_thrift.AssignerAdengineService `inject:"rpc_glory_feed"`
	GloryV3Service   assigner_engine_thrift.AssignerAdengineService `inject:"rpc_glory_v3"`
	UpstreamIndex    int                                            `inject:"upstream_index"`
}

func (r *RecallGlory) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryRecall = recall.NewTelemetry(name, config)
	r.TelemetryRecallFunc = r.Recall
	return r, nil
}

func (r *RecallGlory) Recall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	bizContext := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if adxCtx.IsAdQuantity {
		return nil, nil
	}
	if len(adxCtx.Upstreams) == 0 || r.UpstreamIndex >= len(adxCtx.Upstreams) {
		return nil, nil
	}
	upstreams := adxCtx.Upstreams[r.UpstreamIndex]

	if !slices.Contains(upstreams, adxorder.UpstreamGlory) {
		return nil, nil
	}
	if !r.preCheck(bizContext, adxCtx.ZhihuAdZone) {
		return nil, nil
	}
	return r.getAds(ctx, reqContext, user)
}

func (r *RecallGlory) getAds(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	var res *assigner_engine_thrift.Response
	var err error
	zoneID := reqContext.GetBizContext().ZoneID
	startTime := time.Now()
	defer func() {
		statsd.Timing(fmt.Sprintf(adxModel.RecallTimingMetricsBucket, adxModel.BucketGlory, zoneID), time.Since(startTime))
	}()
	statsd.Increment(fmt.Sprintf(adxModel.RecallCountMetricsBucket, adxModel.BucketGlory, zoneID))
	requestParam := r.buildRequestParam(reqContext, user)
	if reqContext.GetBizContext().ZoneID == int64(adzone.AdZoneID_ADZONE_APP_FEED) {
		res, err = r.GloryFeedService.GetAds(ctx, requestParam)
	} else {
		res, err = r.GloryV3Service.GetAds(ctx, requestParam)
	}
	if err != nil {
		statsd.Increment(fmt.Sprintf(adxModel.RecallTimeoutMetricsBucket, adxModel.BucketGlory, zoneID))
		return nil, nil
	}
	if reqContext.GetBizContext().IsDebug {
		log.Warnf(ctx, "[DebugInfo] Glory Request:%s", json.StructureToJSONString(requestParam))
		log.Warnf(ctx, "[DebugInfo] Glory Response:%s", json.StructureToJSONString(res))
	}
	adxCtx := adxContext.AdxContext(reqContext.GetBizContext().Pandora)
	items, pdbThirds := r.Response(ctx, reqContext, res)
	if pdbThirds != nil && adxCtx.PDBThirds == nil {
		adxCtx.PDBThirds = pdbThirds
	}
	if len(items) == 0 {
		r.writeRealRequestLog(adxCtx, tracklog.NewRealLog(reqContext, user, adxorder.UpstreamGlory))
	}
	if len(items) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverMetricsBucket, adxModel.BucketGlory, zoneID))
	}
	return items, nil
}

func (r *RecallGlory) writeRealRequestLog(adxCtx *adxContext.Context, realRequestLog *tracklog.RealLog) {
	adxCtx.SafeDeliverInfo.AppendKafkaLog(&adxContext.KafkaLog{
		Topic:     adxContext.TopicAdAssignerRealReq,
		LogStruct: realRequestLog,
	})
}

func (r *RecallGlory) preCheck(bizContext *modelContext.Context, zhihuAdZone *zhihuadzone.ZhiHuAdZone) bool {
	if zhihuAdZone.Strategy == zhihuadzone.StrategyPlutusOnly {
		return false
	}
	if zhihuAdZone.Strategy > 0 {
		if bizContext.ZoneID == int64(adzone.AdZoneID_ADZONE_APP_FEED) {
			return true
		} else if bizContext.UserBrushNum >= zhihuAdZone.Strategy {
			return false
		}
	}
	return true
}
