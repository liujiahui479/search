package zplus

import (
	"strconv"
	"strings"

	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (r *RecallZPlus) buildGRPCPlatform(platformType int64) *promotion_deliver.Platform {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return typeconv.ToPointer(promotion_deliver.Platform_AndroidPhone)
	case modelContext.PlatformTypeIOS:
		return typeconv.ToPointer(promotion_deliver.Platform_iPhone)
	case modelContext.PlatformTypeMacosx:
		return typeconv.ToPointer(promotion_deliver.Platform_DesktopMac)
	case modelContext.PlatformTypeWindows:
		return typeconv.ToPointer(promotion_deliver.Platform_DesktopWin)
	case modelContext.PlatformHarmonyApp:
		return typeconv.ToPointer(promotion_deliver.Platform_HarmonyApp)
	default:
		return typeconv.ToPointer(promotion_deliver.Platform_UnKnownPlatform)
	}
}

func (r *RecallZPlus) buildGRPCGender(user *model.FrameUser) *promotion_deliver.Gender {
	switch user.GetBizUser().Gender {
	case modelUser.GenderMale:
		return typeconv.ToPointer(promotion_deliver.Gender_Man)
	case modelUser.GenderFemale:
		return typeconv.ToPointer(promotion_deliver.Gender_Female)
	default:
		return nil
	}
}

func (r *RecallZPlus) buildGRPCRequestParam(reqContext *model.FrameRequestContext, user *model.FrameUser) *promotion_deliver.GetPromotionContentRequest {
	reqCtx := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	source, zone := r.convertSourceGrpcZone(reqCtx.ZoneID)
	param := &promotion_deliver.GetPromotionContentRequest{
		MemberId:  user.MemberId(),
		RequestId: typeconv.ToPointer(reqContext.GetCommonContext().RequestId()),
		Platform:  r.buildGRPCPlatform(reqCtx.PlatformType),
		UserIp:    typeconv.ToPointer(reqCtx.UserIP),
		UserAgent: typeconv.ToPointer(reqCtx.UserAgent),
		Zone:      typeconv.ToPointer(zone),
		Source:    typeconv.ToPointer(source),

		Area:             typeconv.ToPointer(strconv.FormatInt(reqCtx.CityCode, 10)),
		Header:           reqCtx.Headers,
		QuestionId:       r.newInt64(reqCtx.ContentMeta.QuestionID),
		AnswerId:         r.newInt64(reqCtx.ContentMeta.AnswerID),
		Query:            r.newString(reqCtx.Search.Query),
		QuestionTopicIds: reqCtx.ContentMeta.QuestionTopics,
		Preview:          r.newString(adxCtx.AdPreview),
		Gender:           r.buildGRPCGender(user),
		Age:              r.newInt64(user.GetBizUser().Age),
		ArticleId:        r.newInt64(reqCtx.ContentMeta.ArticleID),

		QueryTerm:        r.newString(reqCtx.Search.QueryTerm),
		IsDebug:          typeconv.ToPointer(reqCtx.IsDebug),
		MainQueryTerm:    r.newString(reqCtx.Search.MainQueryTerm),
		MemberHashId:     typeconv.ToPointer(user.MemberHashId()),
		NextContentTitle: typeconv.ToPointer(reqCtx.ContentMeta.NextContentTitle),
		XZaRequestId:     r.newString(reqCtx.Search.SearchHashID),
	}
	header := make(map[string]string, len(param.Header))
	for key, val := range param.Header {
		header[strings.ToLower(key)] = val
	}
	param.Header = header
	if reqCtx.ContentMeta.ArticleID > 0 {
		param.NextArticleInfo = &promotion_deliver.NextArticle{
			CurrentArticleInfo: &promotion_deliver.ArticleInfo{
				ArticleId: reqCtx.ContentMeta.ArticleID,
			},
		}
	}
	if reqCtx.LiveArea > 0 {
		param.LiveArea = typeconv.ToPointer(strconv.FormatInt(reqCtx.LiveArea, 10))
	}
	if adxCtx.AdPreview != "" {
		param.Header["x-ad-preview"] = adxCtx.AdPreview
	}

	if settings := user.GetBizUser().PrivacySettings; settings != nil && !typeconv.ToValue(settings.IsRecommendationAuthorized) {
		param.Header["x-close-recommend"] = "1"
	}
	var clientID string
	if strClientID, ok := param.Header["x-udid"]; ok && strClientID != "" {
		clientID = strClientID
	}
	param.ClientId = typeconv.ToPointer(clientID)
	return param
}

func (r *RecallZPlus) convertSourceGrpcZone(adZoneID int64) (promotion_deliver.Source, promotion_deliver.Zone) {
	var (
		source promotion_deliver.Source
		zone   promotion_deliver.Zone
	)
	switch adZoneID {
	case 1650:
		source = promotion_deliver.Source_FollowSource
		zone = promotion_deliver.Zone_FOLLOW
	}
	return source, zone
}
