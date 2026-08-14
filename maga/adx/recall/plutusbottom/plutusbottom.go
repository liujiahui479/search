package glorybottom

import (
	"context"
	"fmt"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

// @TYPE: recall
type RecallPlutusBottom struct {
	*model.FrameFilterLogic

	UpstreamIndex         int `inject:"upstream_index"`
	ZhihuLiteSupportZones *[]int64
}

func (r *RecallPlutusBottom) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameFilterLogic = model.NewFrameFilterLogic(name, config)
	r.FilterFunc = r.Recall
	if err := apollo.Monitoring("application", "zhihulite_support_plutus_zones", apollo.ParseAsJSON[[]int64], &r.ZhihuLiteSupportZones); err != nil {
		log.Errorf(context.Background(), "RecallPlutusBottom monitoring user_app_list: %s", err)
	}
	return r, nil
}
func (r *RecallPlutusBottom) Recall(_ context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if reqContext.GetBizContext().AppType == modelContext.APPTypeLite && !slices.Contains(*r.ZhihuLiteSupportZones, reqContext.GetBizContext().ZoneID) {
		return nil, nil
	}
	bizContext := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if adxCtx.IsAdQuantity {
		return items, nil
	}
	if len(adxCtx.Upstreams) == 0 || r.UpstreamIndex >= len(adxCtx.Upstreams) {
		return items, nil
	}
	upstreams := adxCtx.Upstreams[r.UpstreamIndex]

	if !slices.Contains(upstreams, adxorder.UpstreamPlutusBottom) {
		return items, nil
	}
	if !r.preCheck(user, adxCtx.ZhihuAdZone) {
		return items, nil
	}
	statsd.Increment(fmt.Sprintf(adxModel.RecallCountMetricsBucket, adxModel.BucketPlutusBottom, reqContext.GetBizContext().ZoneID))
	if len(adxCtx.PlutusBottom) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverMetricsBucket, adxModel.BucketPlutusBottom, reqContext.GetBizContext().ZoneID))
	}
	return append(items, adxCtx.PlutusBottom...), nil
}

func (r *RecallPlutusBottom) preCheck(user *model.FrameUser, zhihuAdZone *zhihuadzone.ZhiHuAdZone) bool {

	if user.GetBizUser().VIPType != nil && *user.GetBizUser().VIPType == modelUser.VIPTypeSVIP {
		return false
	}

	if !zhihuAdZone.BreqPlutus {
		return false
	}
	return true
}
