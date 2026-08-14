package feedfilterv2

import (
	"context"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/duke-git/lancet/slice"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	filterResultOK                              = "OK"
	filterResultEmptyMeta                       = "EMPTY_META"
	filterResultInvalidMeta                     = "INVALID_META"
	filterResultCommunityTag                    = "COMMUNITY_TAG"
	filterResultBlockedMember                   = "BLOCKED_MEMBER"
	filterResultRestrictedTopic                 = "RESTRICTED_TOPIC"
	filterResultSelfCreated                     = "SELF_CREATED"
	filterResultCreateTimeTooShort              = "CREATE_TIME_TOO_SHORT"
	filterResultVIPLimit                        = "VIP_LIMIT"
	filterResultLowCreatorLevelZVideo           = "LOW_CREATOR_LEVEL_ZVIDEO"
	filterResultEmptyVideoBoard                 = "EMPTY_VIDEO_BOARD"
	filterResultContentRegulateCore             = "CONTENT_REGULATE_CORE"
	filterResultContentRegulateCoreNotSet       = "CONTENT_REGULATE_CORE_NOT_SET"
	filterResultEmptyZVideo                     = "EMPTY_ZVIDEO"
	filterResultInvalidContentType              = "INVALID_CONTENT_TYPE"
	filterResultCommercialContent               = "COMMERCIAL_CONTENT"
	filterResultContentRegulateWithoutDel       = "CONTENT_REGULATE_WITHOUT_DEL"
	filterResultLowContentInformation           = "LOW_CONTENT_INFORMATION"
	filterResultTooShortContent                 = "TOO_SHORT_CONTENT"
	filterResultTooShortContentNew              = "TOO_SHORT_CONTENT_NEW"
	articleEmptyMetaVersion                     = "3.0.16"
	zvideoEmptyMetaVersion                      = "3.1.14"
	answerMinContentLength                int64 = 150
	articleMinContentLength               int64 = 100
	answerMinContentInformation                 = 3.09
	articleMinContentInformation                = 4.0
)

type FeedFilterV2 struct {
	*filter.TelemetryFilter
	SkipCreativeIDs map[string]struct{} `config:"skipCreativeIDs"`
}

func (f *FeedFilterV2) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	f.SkipCreativeIDs = f.parseSkipCreativeIDs(config["skipCreativeIDs"])
	return f, nil
}

func (f *FeedFilterV2) Filter(_ context.Context, requestCtx *model.FrameRequestContext, userData *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		reason := f.filterItem(requestCtx, userData, item)
		f.setFilterReason(item, reason)
		if reason == filterResultOK {
			result = append(result, item)
		}
	}
	return result, nil
}

func (f *FeedFilterV2) filterItem(requestCtx *model.FrameRequestContext, userData *model.FrameUser, item *model.FrameItem) string {
	if f.skipFilter(item) {
		return filterResultOK
	}
	if reason := f.contentTypeFilter(item); reason != filterResultOK {
		return reason
	}
	if reason := f.createTimeFilter(item); reason != filterResultOK {
		return reason
	}
	if reason := f.highLevelCreatorFigureVideoFilter(item); reason != filterResultOK {
		return reason
	}
	if reason := f.videoDocFilter(item); reason != filterResultOK {
		return reason
	}
	if reason := f.vipUserUnfinishStoryFilter(userData, item); reason != filterResultOK {
		return reason
	}
	return f.metaFilter(requestCtx, userData, item)
}

func (f *FeedFilterV2) skipFilter(item *model.FrameItem) bool {
	if len(f.SkipCreativeIDs) == 0 {
		return false
	}
	creativeID := strconv.FormatInt(item.GetBizItem().CreativeID, 10)
	_, ok := f.SkipCreativeIDs[creativeID]
	return ok
}

func (f *FeedFilterV2) parseSkipCreativeIDs(raw string) map[string]struct{} {
	res := make(map[string]struct{})
	for _, part := range strings.Split(strings.TrimSpace(raw), ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		res[part] = struct{}{}
	}
	return res
}

func (f *FeedFilterV2) contentTypeFilter(item *model.FrameItem) string {
	switch zplusItem.ZplusItem3(item).DocID.DocType {
	case model.FrameDocTypeAnswer, model.FrameDocTypeArticle, model.FrameDocTypeQuestion, model.FrameDocTypeZVideo, model.FrameDocTypePin:
		return filterResultOK
	default:
		return filterResultInvalidContentType
	}
}

func (f *FeedFilterV2) createTimeFilter(item *model.FrameItem) string {
	if (time.Now().Unix()-zplusItem.ZplusItem3(item).GetContent().GetMeta().CreateTime())/60 < 4 {
		return filterResultCreateTimeTooShort
	}
	return filterResultOK
}

func (f *FeedFilterV2) highLevelCreatorFigureVideoFilter(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if meta.IsHasVideoDoc() && meta.TagEquals(meta.TagCoreProfile(), zplusItem.TAGCORES_FIGURE_TYPE_VIDEO) {
		return filterResultLowCreatorLevelZVideo
	}
	return filterResultOK
}

func (f *FeedFilterV2) videoDocFilter(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if !meta.IsHasVideoDoc() {
		return filterResultOK
	}
	if meta.VideoMeta() == nil || meta.VideoMeta().VideoMedia == nil {
		return filterResultEmptyVideoBoard
	}
	if meta.TagEquals(meta.AuthorTagCoreProfile(), zplusItem.CREATOR_VIDEO_LEVEL_1) {
		return filterResultLowCreatorLevelZVideo
	}
	return filterResultOK
}

func (f *FeedFilterV2) vipUserUnfinishStoryFilter(userData *model.FrameUser, item *model.FrameItem) string {
	if !f.isVIP(userData) {
		return filterResultOK
	}
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if meta.TagEquals(meta.TagCoreProfile(), zplusItem.GENERAL_STORY_UNFINISHED_V2) {
		return filterResultVIPLimit
	}
	return filterResultOK
}

func (f *FeedFilterV2) metaFilter(requestCtx *model.FrameRequestContext, userData *model.FrameUser, item *model.FrameItem) string {
	switch zplusItem.ZplusItem3(item).DocID.DocType {
	case model.FrameDocTypeAnswer:
		if reason := f.answerValidateByMeta(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateByBlockedAuthor(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateBySelfCreated(userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().AuthorID()); reason != filterResultOK {
			return reason
		}
		if reason := f.validateByTopic(requestCtx, userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().TopicIds()); reason != filterResultOK {
			return reason
		}
		return f.answerValidateByVideoLevelAndTag(item)
	case model.FrameDocTypeArticle:
		if reason := f.articleValidateByMeta(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateByBlockedAuthor(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateBySelfCreated(userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().AuthorID()); reason != filterResultOK {
			return reason
		}
		return f.validateByTopic(requestCtx, userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().TopicIds())
	case model.FrameDocTypeZVideo:
		if reason := f.zvideoValidateByMeta(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateByBlockedAuthor(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateBySelfCreated(userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().AuthorID()); reason != filterResultOK {
			return reason
		}
		return f.validateByTopic(requestCtx, userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().TopicIds())
	case model.FrameDocTypePin:
		if reason := f.pinValidateByMeta(item); reason != filterResultOK {
			return reason
		}
		if reason := f.validateByBlockedAuthor(item); reason != filterResultOK {
			return reason
		}
		return f.validateBySelfCreated(userData, zplusItem.ZplusItem3(item).GetContent().GetMeta().AuthorID())
	default:
		return filterResultOK
	}
}

func (f *FeedFilterV2) answerValidateByMeta(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if meta == nil || meta.ContentMeta() == nil || meta.ContentMeta().ContentInfo == nil {
		return filterResultEmptyMeta
	}
	contentInfo := meta.ContentMeta().ContentInfo
	if contentInfo.ExtInfo == nil || contentInfo.Detail == nil || len(contentInfo.Detail.GetURLToken()) <= 1 || contentInfo.Detail.CoverImage == nil || contentInfo.BizExtDetail == nil || contentInfo.BizExtDetail.AnswerBizExt == nil {
		return filterResultEmptyMeta
	}
	if len(meta.Videos()) > 0 && meta.VideoID() == 0 {
		return filterResultEmptyMeta
	}
	if meta.ContentRegulate() == nil {
		return filterResultContentRegulateCoreNotSet
	}
	if meta.SpreadEnable() {
		return filterResultContentRegulateCore
	}
	if meta.SpreadEnableCommercial() {
		return filterResultCommercialContent
	}
	if meta.SpreadEnableWithoutDel() {
		return filterResultContentRegulateWithoutDel
	}
	if !meta.IsVideoAnswer() {
		contentInformationVal := zplusItem.GetTagValueSingle(meta.TagCoreProfile(), zplusItem.CONTENT_INFORMATION)
		contentInformationValFloat, err := strconv.ParseFloat(contentInformationVal, 64)
		if err != nil {
			if meta.GetContentLength() < answerMinContentLength {
				return filterResultTooShortContentNew
			}
		} else if contentInformationValFloat < answerMinContentInformation {
			return filterResultLowContentInformation
		}
	}
	return filterResultOK
}

func (f *FeedFilterV2) answerValidateByVideoLevelAndTag(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	videos := meta.Videos()
	if videos != nil && len(videos) > 0 && videos[0].GetVideoID() > 0 {
		hasNoLevelTag := meta.TagEquals(meta.TagCoreProfile(), zplusItem.CONTENT_SUBJECTIVE_LEVEL_A2345)
		hasLowLevelTag := meta.TagEquals(meta.TagCoreProfile(), zplusItem.CONTENT_SUBJECTIVE_LEVEL_1)
		if hasNoLevelTag || hasLowLevelTag {
			hasUncomfortableTag := meta.TagEquals(meta.TagCoreProfile(), zplusItem.VIDEO_SAFETY_UNCOMFORTABLE)
			hasUnsafeTag := meta.TagEquals(meta.TagCoreProfile(), zplusItem.VIDEO_SAFETY_SAFE_RISK)
			hasVulgarTag := meta.TagEquals(meta.TagCoreProfile(), zplusItem.VIDEO_SAFETY_VULGAR)
			meta.SetIsShowImage(!(hasUncomfortableTag || hasUnsafeTag || hasVulgarTag))
		}
	}
	return filterResultOK
}

func (f *FeedFilterV2) articleValidateByMeta(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if meta == nil || meta.ContentMeta() == nil || meta.ContentMeta().ContentInfo == nil {
		return filterResultEmptyMeta
	}
	contentInfo := meta.ContentMeta().ContentInfo
	if contentInfo.GetAuthorID() == 0 || len(contentInfo.GetTitle()) == 0 || len(contentInfo.GetSummary()) == 0 || contentInfo.Detail == nil || len(contentInfo.Detail.GetURLToken()) <= 1 || contentInfo.Detail.CoverImage == nil || contentInfo.BizExtDetail == nil || contentInfo.BizExtDetail.ArticleBizExt == nil {
		return filterResultEmptyMeta
	}
	if len(meta.Videos()) > 0 && meta.VideoID() == 0 {
		return filterResultEmptyMeta
	}
	if meta.ContentRegulate() == nil {
		return filterResultContentRegulateCoreNotSet
	}
	if meta.SpreadEnable() {
		return filterResultContentRegulateCore
	}
	if meta.SpreadEnableCommercial() {
		return filterResultCommercialContent
	}
	if meta.SpreadEnableWithoutDel() {
		return filterResultContentRegulateWithoutDel
	}
	contentInformationVal := zplusItem.GetTagValueSingle(meta.TagCoreProfile(), zplusItem.CONTENT_INFORMATION)
	contentInformationValFloat, err := strconv.ParseFloat(contentInformationVal, 64)
	if err != nil {
		if meta.GetContentLength() < articleMinContentLength {
			return filterResultTooShortContentNew
		}
	} else if contentInformationValFloat < articleMinContentInformation {
		return filterResultLowContentInformation
	}
	return filterResultOK
}

func (f *FeedFilterV2) zvideoValidateByMeta(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if meta == nil || meta.ContentMeta() == nil || meta.ContentMeta().ContentInfo == nil {
		return filterResultEmptyMeta
	}
	contentInfo := meta.ContentMeta().ContentInfo
	if len(contentInfo.ID) == 0 || contentInfo.AuthorID == 0 || contentInfo.Detail == nil || len(contentInfo.Detail.GetURLToken()) <= 10 || contentInfo.ExtInfo == nil || contentInfo.BizExt == nil || contentInfo.BizExtDetail == nil || contentInfo.BizExtDetail.ZvideoBizExt == nil || contentInfo.MediaDetail == nil || len(contentInfo.MediaDetail.Videos) == 0 || contentInfo.MediaDetail.Videos[0].GetVideoID() == 0 {
		return filterResultEmptyMeta
	}
	if contentInfo.ExtInfo.GetSubtype() == "paid" && contentInfo.ExtInfo.PaidInfo == nil {
		return filterResultEmptyMeta
	}
	if meta.ContentRegulate() == nil {
		return filterResultContentRegulateCoreNotSet
	}
	if meta.SpreadEnable() {
		return filterResultContentRegulateCore
	}
	if meta.SpreadEnableCommercial() {
		return filterResultCommercialContent
	}
	if meta.SpreadEnableWithoutDel() {
		return filterResultContentRegulateWithoutDel
	}
	if len(meta.Title()) <= 4 {
		return filterResultTooShortContent
	}
	return filterResultOK
}

func (f *FeedFilterV2) pinValidateByMeta(item *model.FrameItem) string {
	meta := zplusItem.ZplusItem3(item).GetContent().GetMeta()
	if meta == nil || meta.ContentMeta() == nil || meta.ContentMeta().ContentInfo == nil {
		return filterResultEmptyMeta
	}
	if meta.SpreadEnable() {
		return filterResultContentRegulateCore
	}
	if meta.SpreadEnableCommercial() {
		return filterResultCommercialContent
	}
	if meta.SpreadEnableWithoutDel() {
		return filterResultContentRegulateWithoutDel
	}
	return filterResultOK
}

func (f *FeedFilterV2) validateByBlockedAuthor(item *model.FrameItem) string {
	bizItem := zplusItem.ZplusItem3(item)
	if bizItem.Business != nil && bizItem.Business.IsBlockedAuthor {
		return filterResultBlockedMember
	}
	return filterResultOK
}

func (f *FeedFilterV2) validateBySelfCreated(userData *model.FrameUser, authorID int64) string {
	if userData != nil && authorID != 0 && authorID == userData.MemberId() {
		return filterResultSelfCreated
	}
	return filterResultOK
}

func (f *FeedFilterV2) validateByTopic(requestCtx *model.FrameRequestContext, userData *model.FrameUser, bindTopicIDs []int32) string {
	blackList := f.getBlackList(requestCtx)
	if blackList == nil {
		return filterResultOK
	}
	retainTopicIDs := slice.Intersection(bindTopicIDs, blackList.FilterTopic).([]int32)
	if len(retainTopicIDs) == 0 {
		return filterResultOK
	}
	followTopicIDs := f.getFollowTopicIDs(userData)
	if len(followTopicIDs) == 0 || !slice.ContainSubSlice(followTopicIDs, retainTopicIDs) {
		return filterResultRestrictedTopic
	}
	return filterResultOK
}

func (f *FeedFilterV2) getBlackList(requestCtx *model.FrameRequestContext) *serving.BlackList {
	bizCtx := zplusContext.ZplusContext3(requestCtx)
	if bizCtx == nil || bizCtx.Features == nil {
		return nil
	}
	return bizCtx.Features.BlackList
}

func (f *FeedFilterV2) getFollowTopicIDs(userData *model.FrameUser) []int32 {
	bizUser := zplusUser.ZplusUser3(userData)
	if bizUser == nil || bizUser.UserInterest == nil || len(bizUser.UserInterest.UserFollowTopicIds) == 0 {
		return nil
	}
	res := make([]int32, 0, len(bizUser.UserInterest.UserFollowTopicIds))
	for _, id := range bizUser.UserInterest.UserFollowTopicIds {
		res = append(res, int32(id))
	}
	return res
}

func (f *FeedFilterV2) isVIP(userData *model.FrameUser) bool {
	if userData == nil || userData.GetBizUser() == nil || userData.GetBizUser().VIPType == nil {
		return false
	}
	vipType := *userData.GetBizUser().VIPType
	return vipType == user.VIPTypeVIP || vipType == user.VIPTypeSVIP
}

func (f *FeedFilterV2) setFilterReason(item *model.FrameItem, reason string) {
	bizItem := zplusItem.ZplusItem3(item)
	if bizItem == nil {
		return
	}
	bizItem.FilterReason = reason
	bizItem.GetContent().GetMeta().SetFeedFilterReason(reason)
}
