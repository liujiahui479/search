package precheck

import (
	"context"
	"fmt"
	"reflect"
	"runtime"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/thrift-go/qa_go_thrift/paid_answer"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/brandqadb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/sensitivecontentdb"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/prepare"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

// @TYPE: filter
type CheckPreHandler struct {
	*prepare.TelemetryPreparer

	defaultPreHandlers []preHandler
	preHandlers        map[int64][]preHandler
	UserPackKV         db.KV[int64, bool]                  `inject:"user_pack_kv"`
	PaidKV             db.KV[int64, []int64]               `inject:"paid_kv"`
	BrandQAKV          db.KV[brandqadb.Key, bool]          `inject:"brand_qa_kv"`
	SensitiveContentKV db.KV[sensitivecontentdb.Key, bool] `inject:"sensitive_content_kv"`
	PaidAnswerClient   paid_answer.PaidAnswerService       `inject:"paid_answer_service"`
}

func (f *CheckPreHandler) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryPreparer = prepare.NewTelemetryPreparer(name, config)
	f.defaultPreHandlers = []preHandler{f.zone, f.spiderUA, f.harmony, f.contentRegulate, f.noAdUser, f.userRepeat, f.userPrivacySettings, f.brandQA, f.sensitiveContent, f.blockedCAID}
	f.preHandlers = map[int64][]preHandler{
		modelZone.AdZoneAppLaunch:             {f.userPack},
		modelZone.AdZoneAppFollowFeed:         {f.userPack, f.followFeed},
		modelZone.AdZoneMobileAnswerRecommend: {f.supportSDK},
		modelZone.AdZoneAppAnswerRecommend:    {f.mVersion20},
		modelZone.AdZoneAppQuestionFeed:       {f.paidAnswer},
		modelZone.AdZoneWebQuestionFeed:       {f.paidAnswer, f.answerCount},
		modelZone.AdZoneArticleBottom:         {f.articleBottomPCM, f.new0},
		modelZone.AdZoneAppCommentsCard:       {f.commentCard},
		modelZone.AdZoneAppAnswerNewBig:       {f.new0},
		modelZone.AdZoneFloatCorner:           {f.new0},
		modelZone.AdZoneAppRewardVideo:        {f.welfare},
		modelZone.AdZoneAppRewardTask:         {f.reward},
		modelZone.AdZoneAppRewardWelfare:      {f.welfare},
		modelZone.AdZoneAppRewardSelfWelfare:  {f.welfare},
	}
	f.TelemetryPreparerFunc = f.RealFillUser
	f.MergeUserFunc = f.merge
	f.SetChooseKeyFunc(f.chooseKey)
	return f, nil
}

func (f *CheckPreHandler) RealFillUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, error) {
	filterReason := OK
	defer func() {
		adxContext.AdxContext(requestCtx.GetBizContext().Pandora).PreFilterReason = filterReason
	}()
	isCheck, _ := f.leagueZone(ctx, requestCtx, user)
	if isCheck {
		return true, nil
	}

	if requestCtx.GetBizContext().Preview != nil {
		return true, nil
	}
	preHandlers := f.defaultPreHandlers
	zoneID := requestCtx.GetBizContext().ZoneID
	preHandlers = append(preHandlers, f.preHandlers[zoneID]...)
	for _, ph := range preHandlers {
		startTime := time.Now()
		funcName := f.funcName(ph)
		ok, reason := ph(ctx, requestCtx, user)
		statsd.Timing(fmt.Sprintf(adxModel.CheckTimingMetricsBucket, funcName, zoneID), time.Since(startTime))
		if !ok {
			f.requestErrorLog(requestCtx, user, reason)
			filterReason = reason
			return false, nil
		}
	}

	if filterReason == OK && !adxModel.IsDreamZone(requestCtx.GetBizContext().ZoneID) {
		f.requestErrorLog(requestCtx, user, filterReason)
	}
	return true, nil
}

func (f *CheckPreHandler) merge(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, _ bool) error {
	return nil
}

func (f *CheckPreHandler) chooseKey(_ context.Context, param *model.FrameworkContext) string {
	reason := adxContext.AdxContext(param.RequestContext.GetBizContext().Pandora).PreFilterReason
	if reason != OK {
		return "isBlockTraffic"
	} else {
		return "notBlockTraffic"
	}
}

func (f *CheckPreHandler) requestErrorLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, innerTag string) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	trackLog := tracklog.NewAdxLog(tracklog.ActionTypeRequestErr, requestCtx, user)
	trackLog.InnerTag = innerTag
	adxCtx.SafeDeliverInfo.AppendKafkaLog(&adxContext.KafkaLog{
		Topic:     adxContext.TopicAdAdxLog,
		LogStruct: trackLog,
	})
}

func (f *CheckPreHandler) funcName(i interface{}) string {
	fn := reflect.ValueOf(i)
	fk := runtime.FuncForPC(fn.Pointer())
	name := fk.Name()
	return name[strings.LastIndex(name, ".")+1:]
}
