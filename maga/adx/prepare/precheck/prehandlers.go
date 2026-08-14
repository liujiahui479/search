package precheck

import (
	"context"
	"slices"
	"strings"

	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"git.in.zhihu.com/thrift-go/qa_go_thrift/paid_answer"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/brandqadb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/sensitivecontentdb"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	OK                      = "ok"
	League                  = "reserved_league_zone"
	UserPack                = "reserved_user_pack"
	NoAdUser                = "reserved_no_ad_user"
	UserPrivacy             = "reserved_user_privacy"
	UserRepeat              = "reserved_user_repeat"
	SupportSDK              = "reserved_not_support_sdk"
	ContentRegulate         = "reserved_content_regulate"
	MVersion20              = "reserved_m_version_20"
	PaidAnswer              = "reserved_paid_answer"
	AnswerCount             = "reserved_answer_count"
	BrandQAQuestion         = "reserved_brand_qa_question"
	BrandQAAnswer           = "reserved_brand_qa_answer"
	BrandQAArticle          = "reserved_brand_qa_article"
	SensitiveQuestion       = "reserved_sensitive_question"
	SensitiveAnswer         = "reserved_sensitive_answer"
	SensitiveArticle        = "reserved_sensitive_article"
	Harmony                 = "reserved_harmony"
	SpiderUA                = "reserved_spider_ua"
	Zone                    = "reserved_zone_id"
	ZoneUnavailable         = "reserved_zone_unavailable"
	ArticleBottomPCM        = "reserved_article_pc_m"
	CommentCard             = "reserved_comment_card_android"
	New0Protect             = "reserved_new0_protect"
	RewardMember            = "reserved_reward_member"
	RewardDistributionLimit = "reserved_reward_distribution_limit"
	RewardRequestLimit      = "reserved_reward_request_limit"
	RewardGuardians         = "reserved_reward_guardians"
	RewardCampaignID        = "reserved_reward_campaign_id"
	RewardCampaignIDMatch   = "reserved_reward_campaign_id_match"
	BlockedCAID             = "reserved_blocked_caid"
	LowVersion1650          = "reserved_low_version_1650"
	Exp1650                 = "reserved_exp_1650"
	LowSlotPosition         = "reserved_slot_position"
)

type preHandler func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string)

func (f *CheckPreHandler) leagueZone(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	zoneID := requestCtx.GetBizContext().ZoneID
	if zoneID >= 1000 && zoneID <= 1012 {
		return true, OK
	}
	return false, League
}

func (f *CheckPreHandler) userPack(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	if user.MemberId() == 0 {
		return true, OK
	}
	filtered, _ := f.UserPackKV.Get(ctx, user.MemberId())
	if filtered {
		return false, UserPack
	}
	return true, OK
}

func (f *CheckPreHandler) noAdUser(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	value, ok := requestCtx.GetCommonContext().AbMap()[adxModel.CAdFlow]
	if !ok {
		return true, OK
	}
	switch value {
	case "1", "3", "4", "6":
		return false, NoAdUser
	}
	return true, OK
}

func (f *CheckPreHandler) articleBottomPCM(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	v := requestCtx.GetBizContext().ClientVersion
	if v == "" {
		return false, ArticleBottomPCM
	}
	return true, OK
}

func (f *CheckPreHandler) userPrivacySettings(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	privacySettings := user.GetBizUser().PrivacySettings
	if privacySettings == nil || privacySettings.PrivacyModel == nil || typeconv.ToValue(privacySettings.PrivacyModel) == modelUser.PrivacyModelBrowse {
		return false, UserPrivacy
	}
	return true, OK
}

func (f *CheckPreHandler) userRepeat(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	_, ok := requestCtx.GetBizContext().Headers["Return_visit_info"]
	if ok {
		return false, UserRepeat
	}
	return true, OK
}

func (f *CheckPreHandler) supportSDK(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	supportSDK := requestCtx.GetBizContext().Headers["support_sdk"]
	if !(supportSDK == "true" || supportSDK == "1") {
		return false, SupportSDK
	}
	return true, OK
}

func (f *CheckPreHandler) brandQA(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	contentMeta := requestCtx.GetBizContext().ContentMeta
	if contentMeta.QuestionID > 0 {
		result, _ := f.BrandQAKV.Get(ctx, brandqadb.Key{
			ContentID:   contentMeta.QuestionID,
			ContentType: brandqadb.ContentTypeQuestion,
		})
		if result {
			return false, BrandQAQuestion
		}
	}
	if contentMeta.AnswerID > 0 {
		result, _ := f.BrandQAKV.Get(ctx, brandqadb.Key{
			ContentID:   contentMeta.AnswerID,
			ContentType: brandqadb.ContentTypeAnswer,
		})
		if result {
			return false, BrandQAAnswer
		}
	}
	if contentMeta.ArticleID > 0 {
		result, _ := f.BrandQAKV.Get(ctx, brandqadb.Key{
			ContentID:   contentMeta.ArticleID,
			ContentType: brandqadb.ContentTypeArticle,
		})
		if result {
			return false, BrandQAArticle
		}
	}
	return true, OK
}

func (f *CheckPreHandler) contentRegulate(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	if requestCtx.GetBizContext().ContentMeta.IsRegulate {
		return false, ContentRegulate
	}
	return true, OK
}

func (f *CheckPreHandler) mVersion20(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	v := requestCtx.GetBizContext().ClientVersion
	if v == "" {
		return false, MVersion20
	}
	return true, OK
}

func (f *CheckPreHandler) paidAnswer(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	modelCtx := requestCtx.GetBizContext()
	if modelCtx.Headers["ad_position"] != "3" {
		return true, OK
	}
	questionID := modelCtx.ContentMeta.QuestionID
	if questionID == 0 || user.MemberId() == 0 {
		return true, OK
	}
	paidAnswerIDs, _ := f.PaidKV.Get(ctx, questionID)
	if len(paidAnswerIDs) == 0 {
		return true, OK
	}
	orderBy := modelCtx.Headers["order_by"]
	indexMap, _ := f.batchGetPaidAnswerIndex(ctx, questionID, paidAnswerIDs, orderBy)
	for answerID, index := range indexMap {
		if index != 1 && index != 2 {
			continue
		}

		shouldFilter, _ := f.shouldFilterPaidAnswer(ctx, user.MemberId(), answerID)
		if !shouldFilter {
			return false, PaidAnswer
		}
	}
	return true, OK
}

func (f *CheckPreHandler) batchGetPaidAnswerIndex(ctx context.Context, questionID int64, paidAnswerIDs []int64, orderBy string) (map[int64]int64, error) {
	param := paid_answer.NewBatchGetPaidAnswerIndexParam()
	param.QuestionID = questionID
	param.AnswerIds = paidAnswerIDs
	param.OrderBy = typeconv.ToPointer(orderBy)
	return f.PaidAnswerClient.BatchGetPaidAnswerIndex(ctx, param)
}

func (f *CheckPreHandler) shouldFilterPaidAnswer(ctx context.Context, memberID, answerID int64) (bool, error) {
	param := paid_answer.NewShouldFilterPaidAnswerParam()
	param.MemberID = memberID
	param.AnswerID = answerID
	return f.PaidAnswerClient.ShouldFilterPaidAnswer(ctx, param)
}

func (f *CheckPreHandler) answerCount(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	modelCtx := requestCtx.GetBizContext()
	ac := modelCtx.ContentMeta.AnswerCount
	if ac < 5 {
		return false, AnswerCount
	}
	if modelCtx.Headers["ad_position"] == "-1" {
		return false, AnswerCount
	}
	return true, OK
}

func (f *CheckPreHandler) sensitiveContent(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	questionID := requestCtx.GetBizContext().ContentMeta.QuestionID
	if questionID > 0 {
		result, _ := f.SensitiveContentKV.Get(ctx, sensitivecontentdb.Key{ContentID: questionID, ContentType: sensitivecontentdb.ContentTypeQuestion})
		if result {
			return false, SensitiveQuestion
		}
	}
	answerID := requestCtx.GetBizContext().ContentMeta.AnswerID
	if answerID > 0 {
		result, _ := f.SensitiveContentKV.Get(ctx, sensitivecontentdb.Key{ContentID: answerID, ContentType: sensitivecontentdb.ContentTypeAnswer})
		if result {
			return false, SensitiveAnswer
		}
	}

	articleID := requestCtx.GetBizContext().ContentMeta.ArticleID
	if articleID > 0 {
		result, _ := f.SensitiveContentKV.Get(ctx, sensitivecontentdb.Key{ContentID: articleID, ContentType: sensitivecontentdb.ContentTypeArticle})
		if result {
			return false, SensitiveArticle
		}
	}
	return true, OK
}

func (f *CheckPreHandler) harmony(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformHarmonyApp {
		return true, OK
	}
	switch requestCtx.GetBizContext().ZoneID {
	case zone.AdZoneAppLaunch, zone.AdZoneAppSearchPage, zone.AdZoneShortContainerArticle, zone.AdZoneShortContainerAnswer, zone.AdZoneAd8, zone.AdZoneBillboard8, zone.AdZoneBillboard3, zone.AdZoneAd105, zone.AdZoneTopStoryBanner, zone.AdZoneAd30, zone.AdZoneArticleBottom, zone.AdZoneAppRewardVideo:
		return true, OK
	}
	return false, Harmony
}

func (f *CheckPreHandler) spiderUA(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	ua := requestCtx.GetBizContext().UserAgent
	if ua == "" {
		return true, OK
	}
	if strings.Contains(ua, "spider") || strings.Contains(ua, "bot") {
		return false, SpiderUA
	}
	return true, OK
}

func (f *CheckPreHandler) zone(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	if requestCtx.GetBizContext().ZoneID <= 0 {
		return false, Zone
	}
	pandoraContext := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if pandoraContext.ZhihuAdZone == nil {
		return false, ZoneUnavailable
	}
	return true, OK
}

func (f *CheckPreHandler) commentCard(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {

	if requestCtx.GetBizContext().ZoneID != int64(adzone.AdZoneID_ADZONE_APP_COMMENTS_CARD) {
		return true, OK
	}

	if requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid {
		return true, OK
	}
	return false, CommentCard
}

func (f *CheckPreHandler) new0(_ context.Context, _ *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	if user.GetBizUser().New0User {
		return false, New0Protect
	}
	return true, OK
}

func (f *CheckPreHandler) welfare(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	switch requestCtx.GetBizContext().ZoneID {
	case zone.AdZoneAppRewardVideo, zone.AdZoneAppRewardWelfare, zone.AdZoneAppRewardSelfWelfare:
	default:
		return true, OK
	}
	if user.MemberId() == 0 {
		return false, RewardMember
	}
	pandoraContext := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if pandoraContext.RewardRequestCount == -1 || pandoraContext.RewardRequestCount >= 10 {
		pandoraContext.RewardCode = 3
		return false, RewardRequestLimit
	}
	limit := int64(config.GetInt("welfare_reward_limit", 10))
	if limit > 0 && pandoraContext.RewardDistributionCount >= limit {
		pandoraContext.RewardCode = 2
		return false, RewardDistributionLimit
	}
	if pandoraContext.RewardGuardians == "1000" {
		return false, RewardGuardians
	}
	return true, OK
}

func (f *CheckPreHandler) blockedCAID(_ context.Context, _ *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil {
		return true, OK
	}
	for _, caid := range deviceInfo.CAIDs {
		if caid != nil && caid.Caid == "4f18909a3c505ae189b2e58fc3924526" {
			return false, BlockedCAID
		}
	}
	return true, OK
}

func (f *CheckPreHandler) reward(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	if requestCtx.GetBizContext().ZoneID != zone.AdZoneAppRewardTask {
		return true, OK
	}
	if user.MemberId() == 0 {
		return false, RewardMember
	}
	rewardCampaignID := requestCtx.GetBizContext().Headers["reward_campaign_id"]
	if cast.ToInt64(rewardCampaignID) == 0 {
		return false, RewardCampaignID
	}
	rewardCampaignIDs := config.GetStringArray("reward_campaign_ids", ",", []string{})
	if !slices.Contains(rewardCampaignIDs, rewardCampaignID) {
		return false, RewardCampaignIDMatch
	}
	pandoraContext := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if pandoraContext.RewardRequestCount == -1 || pandoraContext.RewardRequestCount >= 10 {
		pandoraContext.RewardCode = 3
		return false, RewardRequestLimit
	}
	limit := int64(config.GetInt("reward_task_limit", 10))
	if limit > 0 && pandoraContext.RewardDistributionCount >= limit {
		pandoraContext.RewardCode = 2
		return false, RewardDistributionLimit
	}
	if pandoraContext.RewardGuardians == "1000" {
		return false, RewardGuardians
	}
	return true, OK
}

func (f *CheckPreHandler) followFeed(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) (bool, string) {
	v := requestCtx.GetBizContext().ClientVersion
	if !version.Compare(v, "10.100.0") {
		return false, LowVersion1650
	}
	expValue := requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_follow_zone"]
	switch expValue {
	case "1", "2", "3":
	default:
		return false, Exp1650
	}
	adSlotPositions := requestCtx.GetBizContext().AdSlotPositions
	if len(adSlotPositions) == 0 {
		return false, LowSlotPosition
	}
	return true, OK
}
