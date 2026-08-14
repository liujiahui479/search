package zplus

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-promotion-deliver-thrift/promotion_deliver_thrift"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/gogo/protobuf/proto"
	"github.com/google/uuid"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

var adZoneMap = map[promotion_deliver_thrift.Zone]int{
	promotion_deliver_thrift.Zone_TS6:                     modelZone.AdZoneTopstory,
	promotion_deliver_thrift.Zone_ANSWER2:                 modelZone.AdZoneAnswer,
	promotion_deliver_thrift.Zone_TS4:                     modelZone.AdZoneAd8,
	promotion_deliver_thrift.Zone_ANSWERBOTTOM:            modelZone.AdZoneAd105,
	promotion_deliver_thrift.Zone_SEARCH:                  modelZone.AdZoneSearch,
	promotion_deliver_thrift.Zone_QUESTION:                modelZone.AdZoneQuestion,
	promotion_deliver_thrift.Zone_RELATEDRECOMMEND:        modelZone.AdZoneRelatedRecommend,
	promotion_deliver_thrift.Zone_ARTICLE:                 modelZone.AdZoneArticle,
	promotion_deliver_thrift.Zone_ZOCA:                    modelZone.AdZoneZoca,
	promotion_deliver_thrift.Zone_BRAND:                   modelZone.AdZoneBrand,
	promotion_deliver_thrift.Zone_Video:                   modelZone.AdZoneVideo,
	promotion_deliver_thrift.Zone_BILLBOARD3:              modelZone.AdZoneBillboard3,
	promotion_deliver_thrift.Zone_BILLBOARD8:              modelZone.AdZoneBillboard8,
	promotion_deliver_thrift.Zone_BILLBOARD20:             modelZone.AdZoneBillboard20,
	promotion_deliver_thrift.Zone_BILLBOARD25:             modelZone.AdZoneBillboard25,
	promotion_deliver_thrift.Zone_SEARCHFIXED:             modelZone.AdZoneSearchZoneF,
	promotion_deliver_thrift.Zone_BILLBOARDHOT:            modelZone.AdZoneBillboardHot,
	promotion_deliver_thrift.Zone_BILLBOARDEVERYONESEEING: modelZone.AdZoneBillboardEveryoneSeeing,
	promotion_deliver_thrift.Zone_ADQUESTION:              modelZone.AdZoneAd30,
	promotion_deliver_thrift.Zone_TSPC:                    modelZone.AdZoneTopStoryPC,
	promotion_deliver_thrift.Zone_TSM:                     modelZone.AdZoneTopStoryM,
}

func (r *RecallZPlus) constructRequestParam(ctx context.Context, requestContext *model.FrameRequestContext, user *model.FrameUser) *promotion_deliver_thrift.PromotionParam {
	source, zone := r.convertSourceZone(requestContext)
	if source == 0 || zone == 0 {
		return nil
	}
	pandoraContext := adxContext.AdxContext(requestContext.GetBizContext().Pandora)
	param := &promotion_deliver_thrift.PromotionParam{
		Header:           requestContext.GetBizContext().Headers,
		QuestionTopicIds: requestContext.GetBizContext().ContentMeta.QuestionTopics,
		MemberID:         user.MemberId(),
		Platform:         r.convertPlatform(requestContext.GetBizContext().PlatformType),
		Gender:           r.convertGender(user),
		QueryTerm:        r.newString(requestContext.GetBizContext().Search.QueryTerm),
		MainQueryTerm:    r.newString(requestContext.GetBizContext().Search.MainQueryTerm),
		XZaRequestID:     r.newString(requestContext.GetBizContext().Search.SearchHashID),
		Zone:             promotion_deliver_thrift.ZonePtr(zone),
		Source:           promotion_deliver_thrift.SourcePtr(source),
		RequestID:        typeconv.ToPointer(requestContext.GetCommonContext().RequestId()),
		UserIP:           typeconv.ToPointer(requestContext.GetBizContext().UserIP),
		UserAgent:        typeconv.ToPointer(requestContext.GetBizContext().UserAgent),
		Preview:          r.newString(pandoraContext.AdPreview),
		StartIndex:       r.newInt64(pandoraContext.StartIndex),
		IsDebug:          typeconv.ToPointer(requestContext.GetBizContext().IsDebug),
		MemberHashID:     typeconv.ToPointer(user.MemberHashId()),
		Query:            r.newString(requestContext.GetBizContext().Search.Query),
		QueryProfile:     r.newString(requestContext.GetBizContext().Search.QueryProfile),
		QuestionID:       r.newInt64(requestContext.GetBizContext().ContentMeta.QuestionID),
		AnswerID:         r.newInt64(requestContext.GetBizContext().ContentMeta.AnswerID),
		ArticleID:        r.newInt64(requestContext.GetBizContext().ContentMeta.ArticleID),
		Age:              r.newInt64(user.GetBizUser().Age),
		NextContentTitle: typeconv.ToPointer(requestContext.GetBizContext().ContentMeta.NextContentTitle),
		Transmission:     promotion_deliver_thrift.NewTransmission(),
	}
	header := make(map[string]string, len(param.Header))
	for key, val := range param.Header {
		header[strings.ToLower(key)] = val
	}
	param.Header = header
	if requestContext.GetBizContext().ContentMeta.ArticleID > 0 {
		param.NextArticleInfo = &promotion_deliver_thrift.NextArticle{
			CurrentArticleInfo: &promotion_deliver_thrift.ArticleInfo{
				ArticleID: requestContext.GetBizContext().ContentMeta.ArticleID,
			},
		}
	}
	if requestContext.GetBizContext().LiveArea > 0 {
		param.LiveArea = typeconv.ToPointer(strconv.FormatInt(requestContext.GetBizContext().LiveArea, 10))
	}
	if pandoraContext.AdPreview != "" {
		param.Header["x-ad-preview"] = pandoraContext.AdPreview
	}

	if settings := user.GetBizUser().PrivacySettings; settings != nil && !typeconv.ToValue(settings.IsRecommendationAuthorized) {
		param.Header["x-close-recommend"] = "1"
	}
	if adxModel.IsNext(requestContext.GetBizContext().ZoneID) {
		param.Header["x-traffic-app"] = "ad-assigner"
	}
	var clientID string
	if strClientID, ok := param.Header["x-udid"]; ok && strClientID != "" {
		clientID = strClientID
	}
	param.ClientID = typeconv.ToPointer(clientID)
	param.Area = typeconv.ToPointer(strconv.FormatInt(requestContext.GetBizContext().CityCode, 10))
	if pandoraContext.TopStoryExp {
		recRequestInfo := &serving.CommercialRecRequestInfo{}
		if len(pandoraContext.LastExposeRecords) > 0 {
			if err := proto.Unmarshal(pandoraContext.LastExposeRecords, recRequestInfo); err != nil {
				log.Errorf(ctx, "convertLoadedQueue unmarshal error: %v", err)
			}
		}
		if len(recRequestInfo.LastPageResult) != 0 {
			lastPageResultByte, _ := json.Marshal(recRequestInfo.LastPageResult)
			param.LastExposeRecords = lastPageResultByte
		}
		param.Header["x-commercial-app-type"] = strconv.Itoa(requestContext.GetBizContext().AppType)
		param.Header["x-za-request-id"] = param.Header["feed-za-request-id"]
		newRequestID := "feed-root:currency:" + uuid.New().String()
		param.RequestID = &newRequestID
		param.LoadedQueue = r.convertLoadedQueue(recRequestInfo)
		param.UserProfile = pandoraContext.UserProfile
		param.FeedUserInfo = pandoraContext.FeedUserInfo
		param.FeedContextInfo = pandoraContext.FeedContextInfo
		param.BlackList = pandoraContext.BlackList
		param.RfdcmFrequency = typeconv.ToPointer(pandoraContext.RfdcmFrequency)
		preview := header["x-ad-preview"]

		if preview == "" {
			preview = header["referer"]
		}
		param.Preview = typeconv.ToPointer(preview)
		param.IsVip = typeconv.ToPointer(user.GetBizUser().VIPType != nil && (*user.GetBizUser().VIPType == modelUser.VIPTypeVIP || *user.GetBizUser().VIPType == modelUser.VIPTypeSVIP))
		zoneID := adZoneMap[param.GetZone()]
		statsd.Increment(fmt.Sprintf("content_deliver_assigner.%s.zone.%d.platform.%d.count", "request", zoneID, requestContext.GetBizContext().PlatformType))
		if header["x-feed-prefetch"] == "1" {
			statsd.Increment(fmt.Sprintf("content_deliver_assigner.%s.prefetch_zone.%d.platform.%d.count", "request", zoneID, requestContext.GetBizContext().PlatformType))
		}
	}
	return param
}

func (r *RecallZPlus) convertLoadedQueue(recRequestInfo *serving.CommercialRecRequestInfo) []*promotion_deliver_thrift.ContentInfo {
	res := make([]*promotion_deliver_thrift.ContentInfo, 0, len(recRequestInfo.GetLastPageResult())*6)

	for _, record := range recRequestInfo.GetLastPageResult() {
		if record == nil {
			continue
		}

		for _, item := range record.ExposeRecordItems {
			var dynamicId *int64
			if item.DynamicId > 0 {
				dynamicId = &item.DynamicId
			}
			res = append(res, &promotion_deliver_thrift.ContentInfo{
				ContentID:      item.Id.Id,
				ContentType:    r.parseContentType(item.Id.DocType),
				SearchScore:    nil,
				DynamicTitleID: nil,
				DynamicID:      dynamicId,
			})
		}
	}
	return res
}

func (r *RecallZPlus) parseContentType(docType content.DocType_Type) promotion_deliver_thrift.PromotionContentType {
	switch docType {
	case content.DocType_Answer:
		return promotion_deliver_thrift.PromotionContentType_ANSWER
	case content.DocType_Article:
		return promotion_deliver_thrift.PromotionContentType_POST
	case content.DocType_Question:
		return promotion_deliver_thrift.PromotionContentType_QUESTION
	case content.DocType_ZVideo:
		return promotion_deliver_thrift.PromotionContentType_ZVIDEO
	case content.DocType_Pin:
		return promotion_deliver_thrift.PromotionContentType_PIN
	default:
		return promotion_deliver_thrift.PromotionContentType(0)
	}
}

func (r *RecallZPlus) convertSourceZone(requestContext *model.FrameRequestContext) (promotion_deliver_thrift.Source, promotion_deliver_thrift.Zone) {
	var (
		source promotion_deliver_thrift.Source
		zone   promotion_deliver_thrift.Zone
	)
	pandoraContext := adxContext.AdxContext(requestContext.GetBizContext().Pandora)
	if pandoraContext.TopStoryExp {
		zone, _ = promotion_deliver_thrift.ZoneFromString(pandoraContext.Zone.String())
		source, _ = promotion_deliver_thrift.SourceFromString(pandoraContext.Source.String())
		return source, zone
	}

	switch requestContext.GetBizContext().ZoneID {
	case modelZone.AdZoneShortContainerAnswer:
		source = promotion_deliver_thrift.Source_ZREC
		zone = promotion_deliver_thrift.Zone_ANSWER2
	case modelZone.AdZoneShortContainerArticle:
		source = promotion_deliver_thrift.Source_ZREC
		zone = promotion_deliver_thrift.Zone_ARTICLE
	case modelZone.AdZoneWebAnswerFeed:
		source = promotion_deliver_thrift.Source_ZREC
		zone = promotion_deliver_thrift.Zone_PCANSWERFEED
	case modelZone.AdZoneWebArticleBottom:
		source = promotion_deliver_thrift.Source_ZREC
		zone = promotion_deliver_thrift.Zone_PCARTICLEBOTTOM
	}
	return source, zone
}

func (r *RecallZPlus) convertPlatform(platformType int64) *promotion_deliver_thrift.Platform {
	var platform *promotion_deliver_thrift.Platform
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		platform = typeconv.ToPointer(promotion_deliver_thrift.Platform_AndroidPhone)
	case modelContext.PlatformTypeIOS:
		platform = typeconv.ToPointer(promotion_deliver_thrift.Platform_iPhone)
	case modelContext.PlatformTypeMacosx:
		platform = typeconv.ToPointer(promotion_deliver_thrift.Platform_DesktopMac)
	case modelContext.PlatformTypeWindows:
		platform = typeconv.ToPointer(promotion_deliver_thrift.Platform_DesktopWin)
	case modelContext.PlatformHarmonyApp:
		platform = typeconv.ToPointer(promotion_deliver_thrift.Platform_HarmonyApp)
	default:
		platform = typeconv.ToPointer(promotion_deliver_thrift.Platform_Unknown)
	}
	return platform
}

func (r *RecallZPlus) convertGender(user *model.FrameUser) *int64 {
	switch user.GetBizUser().Gender {
	case modelUser.GenderMale:
		return typeconv.ToPointer(int64(1))
	case modelUser.GenderFemale:
		return typeconv.ToPointer(int64(0))
	default:
		return nil
	}
}

func (r *RecallZPlus) newString(str string) *string {
	if str == "" {
		return nil
	}
	return typeconv.ToPointer(str)
}

func (r *RecallZPlus) newInt64(it int64) *int64 {
	if it == 0 {
		return nil
	}
	return typeconv.ToPointer(it)
}
