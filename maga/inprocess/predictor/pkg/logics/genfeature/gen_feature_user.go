package genfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/zrec/zfeature-client-go/client"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	user_core "git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	feature_context "git.in.zhihu.com/pb-go/feature-schema-proto/feature/context"
	user1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

type GenUserFeature struct {
	*model.FrameMappingLogic
	abClient client.ZfeatureClient
}

func NewGenUserFeature(name string, config map[string]string) *GenUserFeature {
	l := &GenUserFeature{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		abClient:          client.NewZfeatureClient(),
	}
	l.MappingFunc = l.Mapping
	return l
}

//nolint:misspell
func (m *GenUserFeature) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	contextInfo := &feature.ContextInfo{}
	contextInfo.AdContext = &ad.ContextInfo{}

	contextInfo.AdContext.AdZoneId = util.GetZonID(ctx, requestCtx)
	contextInfo.AdContext.RequestTimestamp = util.GetTimeStamp(ctx, requestCtx)
	contextInfo.AdContext.PlatformTypeValue = util.GetPlatform(ctx, requestCtx)
	contextInfo.AdContext.ScreenWidth = util.GetScreenWidth(ctx, requestCtx)
	contextInfo.AdContext.ScreenHeight = util.GetScreenHeight(ctx, requestCtx)
	contextInfo.AdContext.NetworkType = util.GetNetworkType(ctx, requestCtx)
	contextInfo.AdContext.DeviceType = util.GetDeviceType(ctx, requestCtx)
	contextInfo.AdContext.Manufacturer = util.GetManufacturer(ctx, requestCtx)
	contextInfo.AdContext.Ip = util.GetIP(ctx, requestCtx)
	contextInfo.AdContext.OsRelease = util.GetOSRelease(ctx, requestCtx)
	contextInfo.AdContext.PageIndex = util.GetPageIndex(ctx, requestCtx)
	contextInfo.AdContext.DeviceModel = util.GetDeviceModel(ctx, requestCtx)
	contextInfo.AdContext.AbVersion = util.GetAbVersion(ctx, requestCtx)
	contextInfo.AdContext.RequestId = util.GetRequestID(ctx, requestCtx)
	contextInfo.AdContext.QuestionId = util.GetQuestionId(ctx, requestCtx)
	contextInfo.AdContext.AnswerId = util.GetAnswerId(ctx, requestCtx)

	contextInfo.EffectLeagueContext = &feature_context.EffectLeagueContext{}
	contextInfo.EffectLeagueContext.AppId = util.GetAppIdString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.BundleId = util.GetBundleIdString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.AppVersion = util.GetAppVersionString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.SlotId = util.GetSlotIdString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.SourceType = util.GetSourceTypeString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.RequestId = requestCtx.GetCommonContext().RequestId()
	contextInfo.EffectLeagueContext.OsVersion = util.GetOSReleaseString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.Os = util.GetPlatformString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.Ip = util.GetIPString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.NetworkType = util.GetNetworkTypeString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.Carrier = util.GetCarrierString(ctx, requestCtx)

	requestCtx.DataMap().SetMap(ctx, plutusModel.Feature, contextInfo)
	util.SetContextInfo(ctx, requestCtx, contextInfo)

	memberInfo := util.GetMemberInfo(ctx, user)
	memberInfo.BrushNum = util.GetBrushNum(ctx, user)

	memberInfo.CityCode = util.GetCityCode(ctx, user)
	memberInfo.UserLevel = util.GetUserLevel(ctx, user)
	memberInfo.Gender = util.GetGender(ctx, user)
	memberInfo.Gender = util.GetGender(ctx, user)
	memberInfo.UserMeta = &ad.UserMeta{}
	memberInfo.UserMeta.MemberId = util.GetMemberID(ctx, user)
	memberInfo.UserMeta.DeviceId = util.GetClientID(ctx, user)
	memberInfo.UserMeta.MemberHashId = util.GetMemberHashID(ctx, user)
	memberInfo.UserFrequency = util.GetUserFrequency(ctx, user)
	memberInfo.UserStatisticFeatures = util.GetUserStatisticFeatures(ctx, user)
	memberInfo.DayUserStat = util.GetDayUserStat(ctx, user)

	memberInfo.UserLastCreatives = &ad.UserLastCreatives{}
	memberInfo.UserLastCreatives.UserLastViews = util.GetUserLastViews(ctx, user)
	memberInfo.UserLastCreatives.UserLastClicks = util.GetUserLastClicks(ctx, user)
	memberInfo.UserLastConvs = util.GetUserLastConvs(ctx, user)
	memberInfo.Interests = &ad.Interests{}
	memberInfo.UserCoreTerm = util.GetUserCoreTerm(ctx, user)
	memberInfo.TopicInterests = util.GetTopicInterests(ctx, user)
	memberInfo.UserProfileFeature = util.GetUserProfileFeature(ctx, user)
	memberInfo.UserImportantDegree = util.GetUserImportantDegree(ctx, user)
	memberInfo.FollowTopicIds = util.GetFollowTopicIDs(ctx, user)
	memberInfo.UserLastClicksProduct = util.GetUserLastClicksProduct(ctx, user)
	memberInfo.UserHistoryStatisticInfos = util.GetUserHistoryStatisticInfos(ctx, user)
	{
		userCoreFeature := util.GetUserCoreFeature(ctx, user)
		city := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetCity()
		country := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetCountry()
		province := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetProvince()
		cityLevel := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetCityLevel()
		lastLoginTime := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetLastActionAt()
		brand := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetDeviceBrand()
		deviceModel := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetDeviceModel()
		os := userCoreFeature.GetAppData().GetZhihu().GetZhihuLastActionInfo().GetDeviceOs()
		createdAt := userCoreFeature.GetMeta().GetCreatedAt()
		modifiedAt := userCoreFeature.GetMeta().GetUpdatedAt()
		memberInfo.LastLoginInfo = &ad.LastLoginInfo{
			LastLoginTime: &lastLoginTime,
			LastLoginDevice: &ad.Device{
				Brand:      &brand,
				PhoneModel: &deviceModel,
				Os:         &os,
			},
			LastLoginLocation: &ad.InferLocation{
				City: &ad.City{
					City:      &city,
					CityLevel: &cityLevel,
					Province:  &province,
					Country:   &country,
				},
			},
		}
		if userCoreFeature.GetUserStatus().GetRealname().GetValue() == "1" {
			t := true
			memberInfo.IsRealName = &t
		} else {
			t := false
			memberInfo.IsRealName = &t
		}
		memberType := int32(userCoreFeature.GetMeta().GetType())
		memberInfo.MemberType = &memberType
		memberInfo.CreatedAt = &createdAt
		memberInfo.ModifiedAt = &modifiedAt
	}

	userFeatureRaw, _ := user.DataMap().GetMap(ctx, plutusModel.Feature)
	userFeature, ok := userFeatureRaw.(*feature.UserInfo)
	if !ok || userFeature == nil {
		userFeature = &feature.UserInfo{}
	}

	{
		videoActionsAllWeekConventionsV2 := userFeature.GetAdMember().GetUserVideoActions().GetVideoActionsAll().GetStatisticWeek().GetConventionsV2()
		videoActionsAllWeekVideoPlayFinishV2 := userFeature.GetAdMember().GetUserVideoActions().GetVideoActionsAll().GetStatisticWeek().GetVideoPlayFinishV2()
		videoActionsAllMonthConventionsV2 := userFeature.GetAdMember().GetUserVideoActions().GetVideoActionsAll().GetStatisticMonth().GetConventionsV2()
		videoActionsClickAllWeekConventionsV2 := userFeature.GetAdMember().GetUserVideoActions().GetVideoActionsClickAll().GetStatisticWeek().GetConventionsV2()
		videoActionsClickAllWeekVideoPlayFinishV2 := userFeature.GetAdMember().GetUserVideoActions().GetVideoActionsClickAll().GetStatisticWeek().GetVideoPlayFinishV2()
		videoActionsClickAllMonthConventionsV2 := userFeature.GetAdMember().GetUserVideoActions().GetVideoActionsClickAll().GetStatisticMonth().GetConventionsV2()
		memberInfo.UserVideoActions = &ad.VideoActionMeta{
			VideoActionsAll: &ad.StatisticUnit{
				StatisticWeek: &ad.AdStatisticMetricEntry{
					ConventionsV2:     &videoActionsAllWeekConventionsV2,
					VideoPlayFinishV2: &videoActionsAllWeekVideoPlayFinishV2,
				},
				StatisticMonth: &ad.AdStatisticMetricEntry{
					ConventionsV2: &videoActionsAllMonthConventionsV2,
				},
			},
			VideoActionsClickAll: &ad.StatisticUnit{
				StatisticWeek: &ad.AdStatisticMetricEntry{
					ConventionsV2:     &videoActionsClickAllWeekConventionsV2,
					VideoPlayFinishV2: &videoActionsClickAllWeekVideoPlayFinishV2,
				},
				StatisticMonth: &ad.AdStatisticMetricEntry{
					ConventionsV2: &videoActionsClickAllMonthConventionsV2,
				},
			},
		}
	}

	uu := &user_core.User{}
	uu.AppData = &user_core.User_AppData{}
	uu.AppData.Zhihu = userFeature.GetUser().GetAppData().GetZhihu()
	uu.AiProfile = userFeature.GetUser().GetAiProfile()

	uZplus := &user1.ZplusUser{}
	uZplus.UserFeedEmbedding = util.GetUeFeed(ctx, user)
	uZplus.UserGameStatis = &user1.UserGameStatis{}

	uZplus.UserGameStatis.Last_3DGameClick = util.GetUserGameClick3d(ctx, user)
	uZplus.UserGameStatis.Last_7DGameClick = util.GetUserGameClick7d(ctx, user)
	uZplus.UserGameStatis.Last_30DGameClick = util.GetUserGameClick30d(ctx, user)
	uZplus.UserGameStatis.Last_60DGameClick = util.GetUserGameClick60d(ctx, user)

	uZplus.UserGameStatis.Last_3DGameInteraction = util.GetUserGameInteraction3d(ctx, user)
	uZplus.UserGameStatis.Last_7DGameInteraction = util.GetUserGameInteraction7d(ctx, user)
	uZplus.UserGameStatis.Last_30DGameInteraction = util.GetUserGameInteraction30d(ctx, user)
	uZplus.UserGameStatis.Last_60DGameInteraction = util.GetUserGameInteraction60d(ctx, user)

	effectLeagueUser := &user1.EffectLeagueUser{
		MemberId:    util.GetMemberIDInt64(ctx, user),
		Oaid:        util.GetOaidString(ctx, user),
		Imei:        util.GetImeiString(ctx, user),
		Idfa:        util.GetIdfaString(ctx, user),
		Caid1:       util.GetCaid1String(ctx, user),
		Caid2:       util.GetCaid2String(ctx, user),
		IdfaMd5:     util.GetIdfaMd5String(ctx, user),
		OaidMd5:     util.GetOaidMd5String(ctx, user),
		Brand:       util.GetManufacturerString(ctx, requestCtx),
		Model:       util.GetDeviceModelString(ctx, requestCtx),
		UserAgent:   util.GetUserAgentString(ctx, user),
		AppList:     util.GetAppList(ctx, user),
		CrowTagList: util.GetCrowTagList(ctx, user),
		OneId:       util.GetOneIdInt64(ctx, user),
	}

	newFeature := &feature.UserInfo{
		AdMember:           memberInfo,
		TagCoreInfo:        userFeature.TagCoreInfo,
		Action:             userFeature.Action,
		Member:             userFeature.Member,
		Ai:                 userFeature.Ai,
		CreatorInfo:        userFeature.CreatorInfo,
		User:               uu,
		LastNAggregate:     userFeature.GetLastNAggregate(),
		LastNTextAggregate: userFeature.GetLastNTextAggregate(),
		Common:             userFeature.GetCommon(),
		Stats:              userFeature.GetStats(),
		VipInfo:            userFeature.GetVipInfo(),
		Youmeng:            userFeature.GetYoumeng(),

		ClusterStat:      userFeature.GetClusterStat(),
		ZplusUser:        uZplus,
		Getui:            userFeature.Getui,
		EffectLeagueUser: effectLeagueUser,
	}

	id := util.GetMemberIDInt64(ctx, user)
	list := []*serving.FeatureInfo{{UserInfo: newFeature}}
	m.abClient.ModifyFeatureList("effect-ad-user", id, list)

	util.SetUserInfo(ctx, user, newFeature)
	util.SetMemberInfo(ctx, user, memberInfo)

	return nil
}
