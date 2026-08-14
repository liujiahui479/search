package zplus

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"git.in.zhihu.com/one-rpc-go/thrift-promotion-deliver-thrift/promotion_deliver_thrift"
	"github.com/Masterminds/semver"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/zplusblackuser"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	harmonyClientTopstoryNotSupport = "<10.66.0"
	clientTopstoryNotSupport        = "<6.22.0"
)

// @TYPE: recall
type RecallZPlus struct {
	*recall.TelemetryRecall

	UpstreamIndex int                         `inject:"upstream_index"`
	BlackUsers    *zplusblackuser.BlacklistKV `inject:"zplus_user_black"`

	ZPlusNextAnswerService      promotion_deliver_thrift.PromotionDeliverService `inject:"rpc_zplus_next_answer"`
	ZPlusNextArticleService     promotion_deliver_thrift.PromotionDeliverService `inject:"rpc_zplus_next_article"`
	ZPlusPcAnswerFeedService    promotion_deliver_thrift.PromotionDeliverService `inject:"rpc_zplus_pc_answer_feed"`
	ZPlusPcArticleBottomService promotion_deliver_thrift.PromotionDeliverService `inject:"rpc_zplus_pc_article_bottom"`
	ZPlusFeed                   promotion_deliver_thrift.PromotionDeliverService `inject:"rpc_zplus_feed"`
	ZPlusGRPCClient             promotion_deliver.PromotionDeliverServiceClient  `inject:"rpc_zplus_grpc"`
	puUserBlackList             *[]int64
}

func (r *RecallZPlus) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryRecall = recall.NewTelemetry(name, config)
	r.TelemetryRecallFunc = r.Recall
	if err := apollo.Monitoring("application", "puUserBlackList", r.parsePuUserBlackList, &r.puUserBlackList); err != nil {
		log.Fatalf(context.Background(), "monitoring zplus puUserBlackList: %s", err)
	}
	return r, nil
}

func (r *RecallZPlus) parsePuUserBlackList(blackList string) ([]int64, error) {
	if blackList == "" {
		return []int64{}, nil
	}
	sUsers := strings.Split(blackList, ",")
	users := make([]int64, 0, len(sUsers))
	for _, sUser := range sUsers {
		u, err := strconv.ParseInt(sUser, 10, 64)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, nil
}

func (r *RecallZPlus) Recall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	bizContext := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if adxCtx.IsAdQuantity {
		return nil, nil
	}
	if len(adxCtx.Upstreams) == 0 || r.UpstreamIndex >= len(adxCtx.Upstreams) {
		return nil, nil
	}
	upstreams := adxCtx.Upstreams[r.UpstreamIndex]

	if !slices.Contains(upstreams, adxorder.UpstreamZPlus) {
		return nil, nil
	}
	if !r.preCheck(reqContext, user, adxCtx.ZhihuAdZone) {
		return nil, nil
	}
	if reqContext.GetBizContext().ZoneID == modelZone.AdZoneAppFollowFeed {
		return r.getGRPCAds(ctx, reqContext, user), nil
	}
	return r.getAds(ctx, reqContext, user), nil
}

func (r *RecallZPlus) preCheck(requestContext *model.FrameRequestContext, user *model.FrameUser, zhihuAdZone *zhihuadzone.ZhiHuAdZone) bool {
	zoneID := requestContext.GetBizContext().ZoneID
	if user.MemberId() == 0 && (adxModel.IsNext(zhihuAdZone.ZoneID) || adxModel.IsZplusPcZone(zhihuAdZone.ZoneID)) {
		statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonFilter, zoneID, adxModel.BucketZPlus, "empty_member"))
		return false
	}
	if !zhihuAdZone.BreqPlutus {
		statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonFilter, zoneID, adxModel.BucketZPlus, "only_brand"))
		return false
	}
	if adxContext.AdxContext(requestContext.GetBizContext().Pandora).TopStoryExp {
		if requestContext.GetBizContext().PlatformType == modelContext.PlatformHarmonyApp && r.clientVersionMatch(requestContext.GetBizContext().ClientVersion, harmonyClientTopstoryNotSupport) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonFilter, zoneID, adxModel.BucketZPlus, "harmony_client_version"))
			return false
		}
		if r.clientVersionMatch(requestContext.GetBizContext().ClientVersion, clientTopstoryNotSupport) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonFilter, zoneID, adxModel.BucketZPlus, "not_support_version"))
			return false
		}

		if *r.puUserBlackList != nil && !slices.Contains(*r.puUserBlackList, user.MemberId()) && r.BlackUsers.Get(user.MemberId()) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonFilter, zoneID, adxModel.BucketZPlus, "black_user"))
			return false
		}
	}
	return true
}

func (r *RecallZPlus) getGRPCAds(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) []*model.FrameItem {
	startTime := time.Now()
	zoneID := reqContext.GetBizContext().ZoneID
	defer func() {
		statsd.Timing(fmt.Sprintf(adxModel.RecallTimingMetricsBucket, adxModel.BucketZPlus, zoneID), time.Since(startTime))
	}()
	statsd.Increment(fmt.Sprintf(adxModel.RecallCountMetricsBucket, adxModel.BucketZPlus, zoneID))
	param := r.buildGRPCRequestParam(reqContext, user)
	if param == nil {
		log.Errorf(ctx, "zplus.param is nil requestID:%s", reqContext.GetCommonContext().RequestId())
		return nil
	}
	ads, err := r.ZPlusGRPCClient.GetPromotionContent(ctx, param)
	if err != nil {
		statsd.Increment(fmt.Sprintf(adxModel.RecallTimeoutMetricsBucket, adxModel.BucketZPlus, zoneID))
		return nil
	}
	items := r.buildGRPCResponse(reqContext, ads)
	if len(items) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverMetricsBucket, adxModel.BucketZPlus, zoneID))
	}
	return items
}

func (r *RecallZPlus) getAds(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) []*model.FrameItem {
	client := r.client(reqContext)
	if client == nil {
		log.Errorf(ctx, "zplus.param is nil adzondID %d", reqContext.GetBizContext().ZoneID)
		return nil
	}
	startTime := time.Now()
	zoneID := reqContext.GetBizContext().ZoneID
	defer func() {
		statsd.Timing(fmt.Sprintf(adxModel.RecallTimingMetricsBucket, adxModel.BucketZPlus, zoneID), time.Since(startTime))
	}()
	statsd.Increment(fmt.Sprintf(adxModel.RecallCountMetricsBucket, adxModel.BucketZPlus, zoneID))
	param := r.constructRequestParam(ctx, reqContext, user)
	if param == nil {
		log.Errorf(ctx, "zplus.param is nil requestID:%s", reqContext.GetCommonContext().RequestId())
		return nil
	}
	ads, err := client.GetPromotionContentV2(ctx, param)
	if err != nil {
		statsd.Increment(fmt.Sprintf(adxModel.RecallTimeoutMetricsBucket, adxModel.BucketZPlus, zoneID))
		return nil
	}
	if reqContext.GetBizContext().IsDebug {
		log.Warnf(ctx, "[DebugInfo] ZPlus Request:%s", json.StructureToJSONString(param))
		log.Warnf(ctx, "[DebugInfo] ZPlus Response:%s", json.StructureToJSONString(ads))
	}

	items := r.constructResponse(ctx, reqContext, ads)
	if len(items) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverMetricsBucket, adxModel.BucketZPlus, zoneID))
	}
	return items
}

func (r *RecallZPlus) client(requestContext *model.FrameRequestContext) promotion_deliver_thrift.PromotionDeliverService {
	switch requestContext.GetBizContext().ZoneID {
	case int64(adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ANSWER):
		return r.ZPlusNextAnswerService

	case int64(adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ARTICLE):
		return r.ZPlusNextArticleService
	case int64(adzone.AdZoneID_ADZONE_PC_ANSWER_FEED):
		return r.ZPlusPcAnswerFeedService
	case int64(adzone.AdZoneID_ADZONE_PC_ARTICLE_BOTTOM):
		return r.ZPlusPcArticleBottomService
	}
	if adxContext.AdxContext(requestContext.GetBizContext().Pandora).TopStoryExp {
		return r.ZPlusFeed
	}
	return nil
}

func (r *RecallZPlus) clientVersionMatch(version string, condition string) bool {
	constrain, err := semver.NewConstraint(condition)
	if err != nil {
		return false
	}
	v, err := semver.NewVersion(version)
	if err != nil {
		return false
	}
	return constrain.Check(v)
}
