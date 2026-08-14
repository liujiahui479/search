package plutus

import (
	"strconv"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (r *RecallPlutus) buildRequestParam(reqContext *model.FrameRequestContext, user *model.FrameUser) *assigner_engine_thrift.Request {
	reqCtx := reqContext.GetBizContext()
	reqUser := user.GetBizUser()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	exp := reqContext.GetCommonContext().AbMap()["recommend_bu_client_domain:ci_m_ad"]
	return &assigner_engine_thrift.Request{
		Network:             r.convertNetwork(reqUser.DeviceInfo.Network),
		PlatformType:        r.convertPlatform(reqCtx.PlatformType),
		Gender:              r.convertGender(reqUser.Gender),
		VipType:             r.convertVIPType(reqUser.VIPType),
		UserPrivacySettings: r.constructUserPrivacySettings(reqUser.PrivacySettings),
		PvIds:               reqCtx.PVIDs,
		UserIP:              reqCtx.UserIP,
		UserAgent:           reqCtx.UserAgent,
		AdIds:               adxCtx.AdIDs,
		Prefetch:            reqCtx.Prefetch,
		SearchWords:         reqCtx.Search.SearchWords,
		LogRequest:          adxCtx.LogRequest,
		IsDebug:             reqCtx.IsDebug,
		Info:                buildRequestHeaders(reqCtx.Headers, reqUser.OneID, reqCtx.ZoneID, exp),
		MediaType:           adxCtx.MediaType,
		AdSlotPositions:     reqCtx.AdSlotPositions,
		QueryBertD64:        reqCtx.Search.QueryBertD64,
		QueryBertD128:       reqCtx.Search.QueryBertD128,
		TopicToken:          reqCtx.ContentMeta.TopicToken,
		Size:                adxCtx.AdSize,
		VideoNum:            adxCtx.VideoNum,
		NonFullSize:         adxCtx.NonFullSize,
		ZmSessionID:         adxCtx.ZMSessionID,
		IsRecommend:         adxCtx.IsRecommend,
		Age:                 r.newInt64(reqUser.Age),
		ChannelID:           r.newInt64(reqCtx.ChannelID),
		CityCode:            r.newInt64(reqCtx.LiveArea),
		Scroll:              r.newString(reqCtx.Scroll),
		Location:            r.newString(reqCtx.Location),
		AdPreview:           r.newString(adxCtx.AdPreview),
		Extension:           r.newString(adxCtx.Extension),
		BrushNum:            r.newInt64(reqCtx.UserBrushNum),
		Query:               r.newString(reqCtx.Search.Query),
		ArticleID:           r.newInt64(reqCtx.ContentMeta.ArticleID),
		QuestionID:          r.newInt64(reqCtx.ContentMeta.QuestionID),
		AnswerID:            r.newInt64(reqCtx.ContentMeta.AnswerID),
		TopicID:             r.newInt64(reqCtx.ContentMeta.TopicID),
		ContentLen:          r.newInt64(reqCtx.ContentMeta.ContentLen),
		FlowType:            r.newString(adxCtx.FlowType),
		Version:             r.newString(reqCtx.ClientVersion),
		StartType:           r.newString(string(reqCtx.StartType)),
		QueryProfile:        r.newString(reqCtx.Search.QueryProfile),
		Resolution:          r.newString(reqUser.DeviceInfo.Resolution),
		RoundtableToken:     r.newString(reqCtx.ContentMeta.RoundTableToken),
		QuestionToken:       r.newString(strconv.FormatInt(reqCtx.ContentMeta.QuestionToken, 10)),
		Suger:               typeconv.ToPointer(reqCtx.Sugar),
		AppZa:               typeconv.ToPointer(reqCtx.AppZa),
		AdZoneID:            typeconv.ToPointer(reqCtx.ZoneID),
		Referer:             typeconv.ToPointer(reqCtx.Referer),
		MemberHashID:        typeconv.ToPointer(user.MemberHashId()),
		UserTrackID:         typeconv.ToPointer(reqUser.UserTrackID),
		IsNewUser:           typeconv.ToPointer(reqUser.IsNewUser),
		UserID:              typeconv.ToPointer(strconv.FormatInt(user.MemberId(), 10)),
		PvID:                typeconv.ToPointer(reqContext.GetCommonContext().RequestId()),
		AppList:             reqUser.InstalledAPPList,
		BundleID:            typeconv.ToPointer(reqCtx.BundleID),
		MediaSourceType:     typeconv.ToPointer(reqCtx.MediaSourceType),
		BundleVersion:       typeconv.ToPointer(reqCtx.BundleVersion),
		AppListNew:          reqUser.NewInstalledAPPList,
	}
}

func buildRequestHeaders(headers map[string]string, oneID, zoneID int64, exp string) map[string]string {
	result := make(map[string]string, len(headers)+1)
	for key, value := range headers {
		result[key] = value
	}
	if modelZone.IsMSDKZone(zoneID) && result["device_source"] == "oneid" && exp == "1" {
		result["device_source"] = ""
		if deviceSourceType := result["device_source_type"]; deviceSourceType != "" {
			result[deviceSourceType] = ""
		}
	}
	if oneID != 0 {
		result["one_id"] = strconv.FormatInt(oneID, 10)
	}
	return result
}

func (r *RecallPlutus) newString(str string) *string {
	if str == "" {
		return nil
	}
	return typeconv.ToPointer(str)
}

func (r *RecallPlutus) newInt64(it int64) *int64 {
	if it == 0 {
		return nil
	}
	return typeconv.ToPointer(it)
}

func (r *RecallPlutus) convertNetwork(network int64) *assigner_engine_thrift.NetWork {
	switch network {
	case modelContext.NetworkTypeWIFI:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_WIFI)
	case modelContext.NetworkType2G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G2)
	case modelContext.NetworkType3G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G3)
	case modelContext.NetworkType4G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G4)
	case modelContext.NetworkType5G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G5)
	default:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_DEFAULT)
	}
}

func (r *RecallPlutus) convertPlatform(platformType int64) *assigner_engine_thrift.PlatformType {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_ANDROID)
	case modelContext.PlatformTypeIOS:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_IOS)
	case modelContext.PlatformTypeMacosx:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_MACOSX)
	case modelContext.PlatformTypeWindows:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_WINDOWS)
	case modelContext.PlatformHarmonyApp:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_HARMONY)
	default:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_DEFAULT)
	}
}

func (r *RecallPlutus) convertGender(gender modelUser.Gender) *assigner_engine_thrift.Gender {
	switch gender {
	case modelUser.GenderMale:
		return typeconv.ToPointer(assigner_engine_thrift.Gender_MALE)
	case modelUser.GenderFemale:
		return typeconv.ToPointer(assigner_engine_thrift.Gender_FEMALE)
	case modelUser.GenderDefault:
		return typeconv.ToPointer(assigner_engine_thrift.Gender_DEFAULT)
	default:
		return nil
	}
}

func (r *RecallPlutus) convertVIPType(vipType *modelUser.VIPType) *assigner_engine_thrift.VipType {
	if vipType == nil {
		return nil
	}
	switch typeconv.ToValue(vipType) {
	case modelUser.VIPTypeNormal:
		return typeconv.ToPointer(assigner_engine_thrift.VipType_Normal)
	case modelUser.VIPTypeVIP:
		return typeconv.ToPointer(assigner_engine_thrift.VipType_VIP)
	case modelUser.VIPTypeSVIP:
		return typeconv.ToPointer(assigner_engine_thrift.VipType_SVIP)
	default:
		return typeconv.ToPointer(assigner_engine_thrift.Request_VipType_DEFAULT)
	}
}

func (r *RecallPlutus) constructUserPrivacySettings(privacySettings *modelUser.UserPrivacySettings) *assigner_engine_thrift.UserPrivacySettings {
	if privacySettings == nil {
		return nil
	}
	return &assigner_engine_thrift.UserPrivacySettings{
		PrivacyModel:               typeconv.ToPointer(assigner_engine_thrift.PrivacyModel(*privacySettings.PrivacyModel)),
		IsRecommendationAuthorized: privacySettings.IsRecommendationAuthorized,
	}
}
