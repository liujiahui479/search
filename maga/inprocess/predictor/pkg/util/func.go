package util

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util/gf"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/gogo/protobuf/proto"
)

func GetUserInfo(ctx context.Context, user *model.FrameUser) *feature.UserInfo {
	userFeature1, ok := user.DataMap().GetMap(ctx, plutusModel.Feature)
	if ok {
		userFeature2, ok := userFeature1.(*feature.UserInfo)
		if ok && userFeature2 != nil {
			return userFeature2
		}
	}
	return &feature.UserInfo{}
}

func GetUserInfoBytes(ctx context.Context, user *model.FrameUser) []byte {
	userFeature := GetUserInfo(ctx, user)
	userFeatureBytes, _ := proto.Marshal(userFeature)
	return userFeatureBytes
}

func SetUserInfo(ctx context.Context, user *model.FrameUser, userInfo *feature.UserInfo) {
	user.DataMap().SetMap(ctx, plutusModel.Feature, userInfo)
	plutusUser.PlutusUser(user.GetBizUser().Pandora).ZhihuFeature = userInfo
}

func GetMemberInfo(ctx context.Context, user *model.FrameUser) *ad.MemberInfo {
	memberInfo1, ok := user.DataMap().GetMap(ctx, MemberInfo)
	if ok {
		memberInfo2, _ := memberInfo1.(*ad.MemberInfo)
		return memberInfo2
	} else {
		return &ad.MemberInfo{}
	}
}

func SetMemberInfo(ctx context.Context, user *model.FrameUser, memberInfo *ad.MemberInfo) {
	user.DataMap().SetMap(ctx, MemberInfo, memberInfo)
	plutusUser.PlutusUser(user.GetBizUser().Pandora).ZhihuMemberInfo = memberInfo
}

func GetRankConvRate(ctx context.Context, item *model.FrameItem) float64 {
	rankConvRate, ok := item.GetFloat64(ctx, RankConvRate)
	if ok {
		return rankConvRate
	}
	return 0.0
}

func GetModelConvRate(ctx context.Context, item *model.FrameItem) float64 {
	modelConvRate, ok := item.GetFloat64(ctx, ModelConvRate)
	if ok {
		return modelConvRate
	}
	return 0.0
}

func GetMemberInfoBytes(ctx context.Context, user *model.FrameUser) []byte {
	memberInfo := GetMemberInfo(ctx, user)
	memberInfoBytes, _ := proto.Marshal(memberInfo)
	return memberInfoBytes
}

func GetMemberID(ctx context.Context, user *model.FrameUser) *int64 {
	memberID, ok := user.DataMap().GetInt64(ctx, plutusModel.MemberID)
	if ok {
		return &memberID
	}
	return nil
}

func SetUeFeed(ctx context.Context, user *model.FrameUser, ueFeed []float32) {
	user.DataMap().SetMap(ctx, UEFeed, ueFeed)
}

func GetUeFeed(ctx context.Context, user *model.FrameUser) []float32 {
	ueFeed1, ok := user.DataMap().GetMap(ctx, UEFeed)
	if ok {
		ueFeed2, ok := ueFeed1.([]float32)
		if ok {
			return ueFeed2
		}
	}
	return make([]float32, 0)
}

func GetMemberIDInt64(ctx context.Context, user *model.FrameUser) int64 {
	memberID, ok := user.DataMap().GetInt64(ctx, plutusModel.MemberID)
	if ok {
		return memberID
	}
	return 0
}

func GetOaidString(ctx context.Context, user *model.FrameUser) string {
	oaid, ok := user.DataMap().GetString(ctx, Oaid)
	if ok {
		return oaid
	}
	return ""
}

func GetImeiString(ctx context.Context, user *model.FrameUser) string {
	imei, ok := user.DataMap().GetString(ctx, Imei)
	if ok {
		return imei
	}
	return ""
}

func GetIdfaString(ctx context.Context, user *model.FrameUser) string {
	idfa, ok := user.DataMap().GetString(ctx, Idfa)
	if ok {
		return idfa
	}
	return ""
}

func GetCaid1String(ctx context.Context, user *model.FrameUser) string {
	caid1, ok := user.DataMap().GetString(ctx, Caid1)
	if ok {
		return caid1
	}
	return ""
}

func GetCaid2String(ctx context.Context, user *model.FrameUser) string {
	caid2, ok := user.DataMap().GetString(ctx, Caid2)
	if ok {
		return caid2
	}
	return ""
}

func GetIdfaMd5String(ctx context.Context, user *model.FrameUser) string {
	idfaMd5, ok := user.DataMap().GetString(ctx, IdfaMd5)
	if ok {
		return idfaMd5
	}
	return ""
}

func GetOaidMd5String(ctx context.Context, user *model.FrameUser) string {
	oaidMd5, ok := user.DataMap().GetString(ctx, OaidMd5)
	if ok {
		return oaidMd5
	}
	return ""
}

func GetUserAgentString(ctx context.Context, user *model.FrameUser) string {
	userAgent, ok := user.DataMap().GetString(ctx, UserAgent)
	if ok {
		return userAgent
	}
	return ""
}

func GetAppList(ctx context.Context, user *model.FrameUser) []string {
	appList, ok := user.DataMap().GetList(ctx, AppList)
	if ok {
		if list, ok := appList.([]string); ok {
			return list
		}
	}
	return nil
}

func GetCrowTagList(ctx context.Context, user *model.FrameUser) []string {
	crowTagList, ok := user.DataMap().GetList(ctx, CrowTagList)
	if ok {
		if list, ok := crowTagList.([]string); ok {
			return list
		}
	}
	return nil
}

func GetOneIdInt64(ctx context.Context, user *model.FrameUser) int64 {
	oneId, ok := user.DataMap().GetInt64(ctx, OneId)
	if ok {
		return oneId
	}
	return 0
}

func GetCreativeInfo(ctx context.Context, item *model.FrameItem) *ad.CreativeInfo {
	creativeInfo, ok := item.GetMap(ctx, CreativeInfo)
	if ok {
		creativeInfo, ok := creativeInfo.(*ad.CreativeInfo)
		if ok {
			return creativeInfo
		}
	}
	return &ad.CreativeInfo{}
}

func SetCreativeInfo(ctx context.Context, item *model.FrameItem, creativeInfo *ad.CreativeInfo) {
	item.SetMap(ctx, CreativeInfo, creativeInfo)
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ZhihuCreativeFeature = creativeInfo
}

func SetContentInfo(ctx context.Context, item *model.FrameItem, contentInfo *feature.ContentInfo) {
	item.SetMap(ctx, plutusModel.Feature, contentInfo)
	plutusItem.PlutusItem(item.GetBizItem().Pandora).ZhihuContentFeature = contentInfo
}

func GetCreativeInfoBytes(ctx context.Context, item *model.FrameItem) []byte {
	creativeInfo := GetCreativeInfo(ctx, item)
	creativeInfoBytes, _ := proto.Marshal(creativeInfo)
	return creativeInfoBytes
}

func GetCreativeIDString(ctx context.Context, item *model.FrameItem) *string {
	creativeID, _ := item.GetInt32(ctx, plutusModel.CreativeID)
	creativeIDString := strconv.FormatInt(int64(creativeID), 10)
	return &creativeIDString
}

func GetCreativeID(ctx context.Context, item *model.FrameItem) int32 {
	creativeID, ok := item.GetInt32(ctx, plutusModel.CreativeID)
	if ok {
		return creativeID
	}
	return 0
}

func GetCrew(ctx context.Context, item *model.FrameItem) *ad.VideoActionMeta {
	videoActionMeta1, ok := item.GetMap(ctx, Crew)
	if ok {
		videoActionMeta2, ok := videoActionMeta1.(*ad.VideoActionMeta)
		if ok {
			return videoActionMeta2
		}
	}
	return nil
}

func GetCreativeMerge(ctx context.Context, item *model.FrameItem) *ad.CreativeInfo {
	creativeInfo, ok := item.GetMap(ctx, CreativeMerge)
	if ok {
		creativeInfo2, ok := creativeInfo.(*ad.CreativeInfo)
		if ok {
			return creativeInfo2
		}
	}
	return nil
}

func GetAdIDString(ctx context.Context, item *model.FrameItem) *string {
	adID, ok := item.GetInt32(ctx, plutusModel.AdID)
	if ok {
		adIDStriing := strconv.FormatInt(int64(adID), 10)
		return &adIDStriing
	}
	return nil
}

func GetTargetType(ctx context.Context, item *model.FrameItem) *string {
	targetType, ok := item.GetString(ctx, TargetType)
	if ok {
		return &targetType
	}
	return nil
}

func GetScreenWidth(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	screenWidth, ok := requestCtx.DataMap().GetString(ctx, ScreenWidth)
	if ok {
		return &screenWidth
	}
	return nil
}

func GetScreenHeight(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	screenHeight, ok := requestCtx.DataMap().GetString(ctx, ScreenHeight)
	if ok {
		return &screenHeight
	}
	return nil
}

func GetIndustryID(ctx context.Context, item *model.FrameItem) *int64 {
	IndustryID, ok := item.GetInt64(ctx, IndustryID)
	if ok {
		return &IndustryID
	}
	return nil
}

func GetCostType(ctx context.Context, item *model.FrameItem) *int32 {
	costType, ok := item.GetInt32(ctx, CostType)
	if ok {
		return &costType
	}
	return nil
}

func GetCostTypeInt32(ctx context.Context, item *model.FrameItem) int32 {
	costType, ok := item.GetInt32(ctx, CostType)
	if ok {
		return costType
	}
	return -1
}

func GetCostTypeInt(ctx context.Context, item *model.FrameItem) int32 {
	costType, ok := item.GetInt32(ctx, CostType)
	if ok {
		return costType
	}
	return -1
}

func GetNetworkType(ctx context.Context, requestCtx *model.FrameRequestContext) *int32 {
	networkType, ok := requestCtx.DataMap().GetInt32(ctx, NetworkType)
	if ok {
		return &networkType
	}
	return nil
}

func GetNetworkTypeString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	t := GetNetworkType(ctx, requestCtx)
	if t == nil {
		return ""
	}
	return strconv.FormatInt(int64(*t), 10)
}

func GetCarrierString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	carrier, ok := requestCtx.DataMap().GetString(ctx, Carrier)
	if ok {
		return carrier
	}
	return ""
}

func GetAppIdString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	appId, ok := requestCtx.DataMap().GetString(ctx, AppId)
	if ok {
		return appId
	}
	return ""
}

func GetBundleIdString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	bundleId, ok := requestCtx.DataMap().GetString(ctx, BundleId)
	if ok {
		return bundleId
	}
	return ""
}

func GetAppVersionString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	appVersion, ok := requestCtx.DataMap().GetString(ctx, AppVersion)
	if ok {
		return appVersion
	}
	return ""
}

func GetSlotIdString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	slotId, ok := requestCtx.DataMap().GetString(ctx, SlotId)
	if ok {
		return slotId
	}
	return ""
}

func GetSourceTypeString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	sourceType, ok := requestCtx.DataMap().GetString(ctx, SourceType)
	if ok {
		return sourceType
	}
	return ""
}

func GetNetworkTypeInt(ctx context.Context, requestCtx *model.FrameRequestContext) int32 {
	t := GetNetworkType(ctx, requestCtx)
	if t == nil {
		return -1
	}
	return *t
}

func GetDeviceType(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	deviceType, ok := requestCtx.DataMap().GetString(ctx, DeviceType)
	if ok {
		return &deviceType
	}
	return nil
}

func GetDeviceTypeString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	t := GetDeviceType(ctx, requestCtx)
	if t == nil {
		return ""
	}
	return *t
}

func GetDeviceModel(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	deviceType, ok := requestCtx.DataMap().GetString(ctx, DeviceModel)
	if ok {
		return &deviceType
	}
	return nil
}

func GetDeviceModelString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	t := GetDeviceModel(ctx, requestCtx)
	if t == nil {
		return ""
	}
	return *t
}

func GetAbVersion(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	s := "plutus-predictor"
	return &s
}

func GetManufacturer(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	manufacturer, ok := requestCtx.DataMap().GetString(ctx, Manufacturer)
	if ok {
		return &manufacturer
	}
	return nil
}

func GetManufacturerString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	t := GetManufacturer(ctx, requestCtx)
	if t == nil {
		return ""
	}
	return *t
}

func GetIP(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	ip, ok := requestCtx.DataMap().GetString(ctx, IP)
	if ok {
		return &ip
	}
	return nil
}

func GetIPString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	ip, ok := requestCtx.DataMap().GetString(ctx, IP)
	if ok {
		return ip
	}
	return ""
}

func GetRequestID(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	requestID := requestCtx.GetCommonContext().RequestId()
	return &requestID
}

func GetOSRelease(ctx context.Context, requestCtx *model.FrameRequestContext) *string {
	OSRelease, ok := requestCtx.DataMap().GetString(ctx, OSRelease)
	if ok {
		return &OSRelease
	}
	return nil
}

func GetOSReleaseString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	OSRelease, ok := requestCtx.DataMap().GetString(ctx, OSRelease)
	if ok {
		return OSRelease
	}
	return ""
}

func GetPageIndex(ctx context.Context, requestCtx *model.FrameRequestContext) *int32 {
	pageIndex, ok := requestCtx.DataMap().GetInt32(ctx, PageIndex)
	if ok {
		return &pageIndex
	}
	return nil
}

//nolint:stylecheck
func GetQuestionId(ctx context.Context, requestCtx *model.FrameRequestContext) *int64 {
	v1, ok := requestCtx.DataMap().GetString(ctx, QuestionId)
	if ok {
		v2, err := strconv.ParseInt(v1, 10, 64)
		if err == nil {
			return &v2
		}
	}
	v2 := int64(0)
	return &v2
}

//nolint:stylecheck
func GetQuestionIdInt(ctx context.Context, requestCtx *model.FrameRequestContext) int64 {
	v1, ok := requestCtx.DataMap().GetString(ctx, QuestionId)
	if ok {
		v2, err := strconv.ParseInt(v1, 10, 64)
		if err == nil {
			return v2
		}
	}
	return 0
}

//nolint:stylecheck
func GetAnswerId(ctx context.Context, requestCtx *model.FrameRequestContext) *int64 {
	v1, ok := requestCtx.DataMap().GetString(ctx, AnswerId)
	if ok {
		v2, err := strconv.ParseInt(v1, 10, 64)
		if err == nil {
			return &v2
		}
	}
	v2 := int64(0)
	return &v2
}

//nolint:stylecheck
func GetAnswerIdInt(ctx context.Context, requestCtx *model.FrameRequestContext) int64 {
	v1, ok := requestCtx.DataMap().GetString(ctx, AnswerId)
	if ok {
		v2, err := strconv.ParseInt(v1, 10, 64)
		if err == nil {
			return v2
		}
	}
	return 0
}

func GetCampaignIDString(ctx context.Context, item *model.FrameItem) *string {
	campaignID, ok := item.GetInt64(ctx, CampaignID)
	if ok {
		campaignIDString := strconv.FormatInt(campaignID, 10)
		return &campaignIDString
	}
	return nil
}

func GetCampaignID(ctx context.Context, item *model.FrameItem) *int64 {
	campaignID, ok := item.GetInt64(ctx, CampaignID)
	if ok {
		return &campaignID
	}
	return nil
}

func GetCampaignIDInt64(ctx context.Context, item *model.FrameItem) int64 {
	campaignID, ok := item.GetInt64(ctx, CampaignID)
	if ok {
		return campaignID
	}
	return 0
}

func GetHasTarget(ctx context.Context, item *model.FrameItem) *int64 {
	hasTarget := int64(1)
	return &hasTarget
}

func GetTemplateID(ctx context.Context, item *model.FrameItem) *int64 {
	templateID, ok := item.GetInt64(ctx, TemplateID)
	if ok {
		return &templateID
	}
	return nil
}

func GetAdvertiserID(ctx context.Context, item *model.FrameItem) *int64 {
	advertiserID, ok := item.GetInt64(ctx, AdvertiserID)
	if ok {
		return &advertiserID
	}
	return nil
}

func GetAdvertiserIDDefault(ctx context.Context, item *model.FrameItem) int64 {
	advertiserID, ok := item.GetInt64(ctx, AdvertiserID)
	if ok {
		return advertiserID
	}
	return 0
}

func GetBrushNum(ctx context.Context, user *model.FrameUser) *int64 {
	brushNum, ok := user.DataMap().GetInt64(ctx, BrushNum)
	if ok {
		if brushNum == 0 {
			brushNum = 1999
		}
		return &brushNum
	}
	return nil
}

func GetCityCode(ctx context.Context, user *model.FrameUser) *int64 {
	cityCode, ok := user.DataMap().GetInt32(ctx, CityCode)
	if ok {
		cityCode2 := int64(cityCode)
		return &cityCode2
	}
	return nil
}

func GetUserLevel(ctx context.Context, user *model.FrameUser) *int32 {
	userLevel, ok := user.DataMap().GetInt32(ctx, UserLevel)
	if ok {
		return &userLevel
	}
	return nil
}

func GetGender(ctx context.Context, user *model.FrameUser) *string {
	gender, ok := user.DataMap().GetString(ctx, Gender)
	if ok {
		return &gender
	}
	return nil
}

func GetAdvertiserIDString(ctx context.Context, item *model.FrameItem) *string {
	advertiserID, ok := item.GetInt64(ctx, AdvertiserID)
	if ok {
		advertiserIDString := strconv.FormatInt(advertiserID, 10)
		return &advertiserIDString
	}
	return nil
}

func GetContentInfo(ctx context.Context, item *model.FrameItem) *feature.ContentInfo {
	contentInfo1, ok := item.GetMap(ctx, plutusModel.Feature)
	if ok {
		contentInfo2, ok := contentInfo1.(*feature.ContentInfo)
		if ok {
			return contentInfo2
		}
	}
	return &feature.ContentInfo{}
}

func GetItemTagFeature(ctx context.Context, item *model.FrameItem) *tag_core.ObjectProfile {
	itemTagFeature1, ok := item.GetMap(ctx, plutusModel.TagFeature)
	if ok {
		itemTagFeature2, ok := itemTagFeature1.(*tag_core.ObjectProfile)
		if ok {
			return itemTagFeature2
		}
	}
	return &tag_core.ObjectProfile{}
}

func GetContentInfoBytes(ctx context.Context, item *model.FrameItem) []byte {
	contentInfo := GetContentInfo(ctx, item)
	contentInfoBytes, _ := proto.Marshal(contentInfo)
	return contentInfoBytes
}

func GetZonID(ctx context.Context, requestCtx *model.FrameRequestContext) *int32 {
	zoneID, ok := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	if ok {
		return &zoneID
	}
	return nil
}

func GetZonIDInt32(ctx context.Context, requestCtx *model.FrameRequestContext) int32 {
	zoneID, ok := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	if ok {
		return zoneID
	}
	return 0
}

func GetZonIDString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	zoneID, ok := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	if ok {
		zoneIDString := strconv.FormatInt(int64(zoneID), 10)
		return zoneIDString
	}
	return ""
}

func GetTimeStamp(ctx context.Context, requestCtx *model.FrameRequestContext) *int64 {
	t := time.Now().UnixMilli()
	return &t
}

func GetPlatform(ctx context.Context, requestCtx *model.FrameRequestContext) *int32 {
	platForm, ok := requestCtx.DataMap().GetInt32(ctx, PlatForm)
	if ok {
		return &platForm
	}
	return nil
}

func GetPlatformString(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	platForm, ok := requestCtx.DataMap().GetInt32(ctx, PlatForm)
	if ok {
		return strconv.FormatInt(int64(platForm), 10)
	}
	return ""
}

func GetPlatformInt(ctx context.Context, requestCtx *model.FrameRequestContext) int32 {
	t := GetPlatform(ctx, requestCtx)
	if t == nil {
		return -1
	}
	return *t
}

func GetAdID(ctx context.Context, item *model.FrameItem) int32 {
	adID, ok := item.GetInt32(ctx, plutusModel.AdID)
	if ok {
		return adID
	}
	return 0
}

func GetProductIDString(ctx context.Context, item *model.FrameItem) *string {
	productID, ok := item.GetInt64(ctx, ProductID)
	if ok {
		productIDString := strconv.FormatInt(productID, 10)
		return &productIDString
	}
	return nil
}

func GetCostRate(ctx context.Context, item *model.FrameItem) *float64 {
	costRate, ok := item.GetFloat64(ctx, CostRate)
	if ok {
		return &costRate
	}
	return nil
}

func GetPeAction(ctx context.Context, item *model.FrameItem) *ad.AdStatisticMetricEntry {
	peAction1, ok := item.GetMap(ctx, PeAction)
	if ok {
		peAction2, ok := peAction1.(*ad.AdStatisticMetricEntry)
		if ok {
			return peAction2
		}
	}
	return nil
}

func GetProductID(ctx context.Context, item *model.FrameItem) *int64 {
	productIDLong, ok := item.GetInt64(ctx, ProductIDLong)
	if ok {
		return &productIDLong
	}
	return nil
}

func GetProductName(ctx context.Context, item *model.FrameItem) *string {
	productName, ok := item.GetString(ctx, ProductName)
	if ok {
		return &productName
	}
	return nil
}

func GetProductNameString(ctx context.Context, item *model.FrameItem) string {
	productName, ok := item.GetString(ctx, ProductName)
	if ok {
		return productName
	}
	return ""
}

func GetContextInfo(ctx context.Context, requestCtx *model.FrameRequestContext) *feature.ContextInfo {
	contextInfo1, ok := requestCtx.DataMap().GetMap(ctx, ContextInfo)
	if ok {
		contextInfo2, ok := contextInfo1.(*feature.ContextInfo)
		if ok {
			return contextInfo2
		}
	}
	return &feature.ContextInfo{}
}

func GetUserEffectSeq(ctx context.Context, requestCtx *model.FrameRequestContext) []string {
	v1, ok := requestCtx.DataMap().GetMap(ctx, UserEffectSeq)
	if ok {
		v2, ok := v1.([]string)
		if ok {
			return v2
		}
	}
	return make([]string, 0)
}

func GetUserEffectSeqMap(ctx context.Context, requestCtx *model.FrameRequestContext) map[string][]int64 {
	v1, ok := requestCtx.DataMap().GetMap(ctx, UserEffectSeqMap)
	if ok {
		v2, ok := v1.(map[string][]int64)
		if ok {
			return v2
		}
	}
	return make(map[string][]int64, 0)
}

func GetProductIDMap(ctx context.Context, requestCtx *model.FrameRequestContext) map[string]string {
	v1, ok := requestCtx.DataMap().GetMap(ctx, ProductIDMap)
	if ok {
		v2, ok := v1.(map[string]string)
		if ok {
			return v2
		}
	}
	return make(map[string]string, 0)
}

func SetContextInfo(ctx context.Context, requestCtx *model.FrameRequestContext, contextInfo *feature.ContextInfo) {
	requestCtx.DataMap().SetMap(ctx, ContextInfo, contextInfo)
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZhihuFeature = contextInfo
}

func GetAdContextInfoBytes(ctx context.Context, requestCtx *model.FrameRequestContext) []byte {
	contextInfo := GetContextInfo(ctx, requestCtx)
	contextInfoBytes, _ := proto.Marshal(contextInfo.AdContext)
	return contextInfoBytes
}

func SetUserFrequency(ctx context.Context, user *model.FrameUser, userFrequency int64) {
	user.DataMap().SetInt64(ctx, UserFrequency, userFrequency)
}

func GetUserFrequency(ctx context.Context, user *model.FrameUser) *int64 {
	userFrequency, ok := user.DataMap().GetInt64(ctx, UserFrequency)
	if ok {
		return &userFrequency
	}
	return nil
}

func SetUserStatisticFeatures(ctx context.Context, user *model.FrameUser, userStatisticFeatures *ad.UserStatisticFeatures) {
	user.DataMap().SetMap(ctx, UserStatisticFeatures, userStatisticFeatures)
}

func GetUserStatisticFeatures(ctx context.Context, user *model.FrameUser) *ad.UserStatisticFeatures {
	userStatisticFeatures1, ok := user.DataMap().GetMap(ctx, UserStatisticFeatures)
	if ok {
		userStatisticFeatures2, ok := userStatisticFeatures1.(*ad.UserStatisticFeatures)
		if ok {
			return userStatisticFeatures2
		}
	}
	return &ad.UserStatisticFeatures{}
}

func GetUserHistoryStatisticInfos(ctx context.Context, user *model.FrameUser) *ad.UserHistoryStatisticInfos {
	return &ad.UserHistoryStatisticInfos{}
}

func GetTopicInterests(ctx context.Context, user *model.FrameUser) []*ad.IntPairDouble {
	topicInterests1, ok := user.DataMap().GetMap(ctx, TopicInterests)
	if ok {
		topicInterests2, ok := topicInterests1.([]*ad.IntPairDouble)
		if ok {
			return topicInterests2
		}
	}
	return nil
}

func GetUserCoreTerm(ctx context.Context, user *model.FrameUser) []*ad.UserCoreTerm {
	memberInfo1, ok := user.DataMap().GetMap(ctx, UserCoreTerm)
	if ok {
		memberInfo2, ok := memberInfo1.(*ad.MemberInfo)
		if ok {
			return memberInfo2.UserCoreTerm
		}
	}
	return nil
}

func SetUserLastCreatives(ctx context.Context, user *model.FrameUser, userLastCreatives *ad.UserLastCreatives, actionType string) {
	user.DataMap().SetMap(ctx, actionType, userLastCreatives)
}

func GetUserLastViews(ctx context.Context, user *model.FrameUser) []*ad.UserLastCreative {
	userLastCreatives1, ok := user.DataMap().GetMap(ctx, UserLastViews)
	if ok {
		userLastCreatives2, ok := userLastCreatives1.(*ad.UserLastCreatives)
		if ok {
			return userLastCreatives2.GetUserLastViews()
		}
	}
	return nil
}

func GetUserLastClicks(ctx context.Context, user *model.FrameUser) []*ad.UserLastCreative {
	userLastCreatives1, ok := user.DataMap().GetMap(ctx, UserLastClicks)
	if ok {
		userLastCreatives2, ok := userLastCreatives1.(*ad.UserLastCreatives)
		if ok {
			return userLastCreatives2.GetUserLastClicks()
		}
	}
	return nil
}

func GetUserVideoActions(ctx context.Context, user *model.FrameUser) *ad.VideoActionMeta {
	videoActionMeta1, ok := user.DataMap().GetMap(ctx, UserVideoActions)
	if ok {
		videoActionMeta2, ok := videoActionMeta1.(*ad.VideoActionMeta)
		if ok {
			return videoActionMeta2
		}
	}
	return nil
}

func GetEcpcFactor(ctx context.Context, item *model.FrameItem) float32 {
	ecpcFactor, ok := item.GetFloat32(ctx, EcpcFactor)
	if ok {
		return ecpcFactor
	}
	return 0.0
}

func SetEcpcFactor(ctx context.Context, item *model.FrameItem, ecpcFactor float32) {
	item.SetFloat32(ctx, EcpcFactor, ecpcFactor)
}

func GetBFString(ctx context.Context, item *model.FrameItem) string {
	bf, ok := item.GetFloat64(ctx, Bf)
	if ok {
		s := strconv.FormatFloat(bf, 'f', -1, 64)
		return s
	}
	return "0"
}

func SetIsBFExpGroup(ctx context.Context, item *model.FrameItem, isBFExpGroup bool) {
	item.SetBool(ctx, IsBFExpGroup, isBFExpGroup)
}

func GetIsBFExpGroup(ctx context.Context, item *model.FrameItem) bool {
	isBFExpGroup, ok := item.GetBool(ctx, IsBFExpGroup)
	if ok {
		return isBFExpGroup
	}
	return false
}

func GetCszBoostRatioString(ctx context.Context, item *model.FrameItem) string {
	ratio, ok := item.GetFloat64(ctx, CszBoostRatio)
	if ok {
		s := strconv.FormatFloat(ratio, 'f', -1, 64)
		return s
	}
	return "1"
}

func GetEstimateCpmBidRawString(ctx context.Context, item *model.FrameItem) string {
	ratio, ok := item.GetFloat32(ctx, EstimateCpmBidRaw)
	if ok {
		s := strconv.FormatFloat(float64(ratio), 'f', -1, 32)
		return s
	}
	return "0"
}

func GetEstimateCpmBidT1String(ctx context.Context, item *model.FrameItem) string {
	ratio, ok := item.GetFloat32(ctx, EstimateCpmBidT1)
	if ok {
		s := strconv.FormatFloat(float64(ratio), 'f', -1, 32)
		return s
	}
	return "0"
}

func GetCszCostRatioString(ctx context.Context, item *model.FrameItem) string {
	ratio, ok := item.GetFloat64(ctx, CszCostRatio)
	if ok {
		s := strconv.FormatFloat(ratio, 'f', -1, 64)
		return s
	}
	return "1"
}

func GetColdStartZeroAd(ctx context.Context, item *model.FrameItem) int32 {
	newAd, ok := item.GetInt32(ctx, ColdStartZeroAd)
	if ok {
		return newAd
	}
	return 0
}

func GetScoreClickBefore(ctx context.Context, item *model.FrameItem) string {
	pctr, ok := item.GetFloat64(ctx, ScoreClickBefore)
	if ok {
		s := strconv.FormatFloat(pctr, 'f', -1, 64)
		return s
	}
	return "0"
}

func GetScoreClickAfter(ctx context.Context, item *model.FrameItem) string {
	pctr, ok := item.GetFloat64(ctx, ScoreClickAfter)
	if ok {
		s := strconv.FormatFloat(pctr, 'f', -1, 64)
		return s
	}
	return "0"
}

func GetOcpmPctr(ctx context.Context, item *model.FrameItem) string {
	pctr, ok := item.GetFloat64(ctx, Ocpm_pCTR)
	if ok {
		s := strconv.FormatFloat(pctr, 'f', -1, 64)
		return s
	}
	return "0"
}

func GetCtcvrFnw(ctx context.Context, item *model.FrameItem) string {
	pctr, ok := item.GetFloat64(ctx, CtcvrFnw)
	if ok {
		s := strconv.FormatFloat(pctr, 'f', -1, 64)
		return s
	}
	return "0"
}

func GetCtcvrOri(ctx context.Context, item *model.FrameItem) string {
	pctr, ok := item.GetFloat64(ctx, CtcvrOri)
	if ok {
		s := strconv.FormatFloat(pctr, 'f', -1, 64)
		return s
	}
	return "0"
}

func GetBF(ctx context.Context, item *model.FrameItem) float64 {
	bf, ok := item.GetFloat64(ctx, Bf)
	if ok {
		return bf
	}
	return 0.0
}

func GetDisCountNightCost(ctx context.Context, item *model.FrameItem) float64 {
	v, ok := item.GetFloat64(ctx, DisCountNightCost)
	if ok {
		return v
	}
	return 1
}

func GetCostRatio(ctx context.Context, item *model.FrameItem) float64 {
	costRatio, ok := item.GetFloat64(ctx, CostRatio)
	if ok {
		return costRatio
	}
	return 1
}

func GetBidPriceFloat32(ctx context.Context, item *model.FrameItem) float32 {
	bidPrice, ok := item.GetFloat32(ctx, BidPrice)
	if ok {
		return bidPrice
	}
	return 0
}

func GetBidPrice(ctx context.Context, item *model.FrameItem) *float64 {
	bidPrice, ok := item.GetFloat32(ctx, BidPrice)
	if ok {
		bidPrice2 := float64(bidPrice)
		return &bidPrice2
	}
	return nil
}

func SetFive311Score(ctx context.Context, item *model.FrameItem, score float64) {
	item.SetFloat64(ctx, Five311Score, score)
}

func SetCreativeViewNumber(ctx context.Context, item *model.FrameItem, viewNumber int64) {
	item.SetInt64(ctx, CreativeViewNumber, viewNumber)
}

func GetCreativeViewNumber(ctx context.Context, item *model.FrameItem) int64 {
	viewNumber, exist := item.GetInt64(ctx, CreativeViewNumber)
	if !exist {
		viewNumber = 0
	}
	return viewNumber
}

func GetFive311Score(ctx context.Context, item *model.FrameItem) float64 {
	score, ok := item.GetFloat64(ctx, Predict5311)
	if !ok {
		return 0
	}
	return score
}

func GetExpValue(requestCtx *model.FrameRequestContext, exp string) string {
	expMap := requestCtx.GetCommonContext().AbMap()
	if v, ok := expMap[exp]; ok && v != "0" {
		return v
	}
	return "0"
}

func GetEstimateCpmBid(ctx context.Context, item *model.FrameItem) float32 {
	bidPrice, ok := item.GetFloat32(ctx, EstimateCpmBid)
	if ok {
		return bidPrice
	}
	return 0
}

func GetEcpm(ctx context.Context, item *model.FrameItem) float32 {
	bidPrice, ok := item.GetFloat32(ctx, plutusModel.Ecpm)
	if ok {
		return bidPrice
	}
	return 0
}

func GetEstimateCpmBidString(ctx context.Context, item *model.FrameItem) string {
	bidPrice := GetEstimateCpmBid(ctx, item)
	return strconv.FormatFloat(float64(bidPrice), 'f', -1, 64)
}

func GetEstimateBid(ctx context.Context, item *model.FrameItem) float32 {
	bidPrice, ok := item.GetFloat32(ctx, EstimateBid)
	if ok {
		return bidPrice
	}
	return 0
}

func GetBidOfCpa(ctx context.Context, item *model.FrameItem) *float64 {
	bidPrice, ok := item.GetFloat32(ctx, BidOfCpa)
	if ok {
		bidPrice2 := float64(bidPrice)
		return &bidPrice2
	}
	return nil
}

func GetBidOfCpaFloat32(ctx context.Context, item *model.FrameItem) float32 {
	bidPrice, ok := item.GetFloat32(ctx, BidOfCpa)
	if ok {
		return bidPrice
	}
	return 0
}

func GetScore(ctx context.Context, item *model.FrameItem) float64 {
	score, ok := item.GetFloat64(ctx, Score)
	if ok {
		return score
	}
	return 0.0
}

func GetModelCVR(ctx context.Context, item *model.FrameItem) float64 {
	modelCVR, ok := item.GetFloat64(ctx, ModelCVR)
	if ok {
		return modelCVR
	}
	return 0.0
}

func GetFinalCVR(ctx context.Context, item *model.FrameItem) float64 {
	rankCVR, ok := item.GetFloat64(ctx, FinalCVR)
	if ok {
		return rankCVR
	}
	return 0.0
}

func GetClientID(ctx context.Context, user *model.FrameUser) *string {
	clientID, ok := user.DataMap().GetString(ctx, ClientID)
	if ok {
		return &clientID
	}
	return nil
}

func GetMemberHashID(ctx context.Context, user *model.FrameUser) *string {
	memberHashID, ok := user.DataMap().GetString(ctx, MemberHashID)
	if ok {
		return &memberHashID
	}
	return nil
}

func GetDayUserStat(ctx context.Context, user *model.FrameUser) *ad.UserStatisticMetricEntry {
	dayUserStat1, ok := user.DataMap().GetMap(ctx, DayUserStat)
	if ok {
		dayUserStat2, ok := dayUserStat1.(*ad.UserStatisticMetricEntry)
		if ok {
			return dayUserStat2
		}
	}
	return nil
}

func GetUserProfileFeature(ctx context.Context, user *model.FrameUser) *ad.UserProfileFeature {
	userProfileFeature1, ok := user.DataMap().GetMap(ctx, UserProfileFeature)
	if ok {
		userProfileFeature2, ok := userProfileFeature1.(*ad.UserProfileFeature)
		if ok {
			return userProfileFeature2
		}
	}
	return nil
}

func GetUserCoreFeature(ctx context.Context, user *model.FrameUser) *user_core.User {
	batchGetUserResponse1, ok := user.DataMap().GetMap(ctx, UserCoreFeature)
	if ok {
		batchGetUserResponse2, ok := batchGetUserResponse1.(*user_core.User)
		if ok {
			return batchGetUserResponse2
		}
	}
	return nil
}

func GetUserImportantDegree(ctx context.Context, user *model.FrameUser) *int32 {
	userImportantDegree, ok := user.DataMap().GetInt32(ctx, UserImportantDegree)
	if ok {
		return &userImportantDegree
	}
	return nil
}

func GetAdActionsToday(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, AdActionsToday)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetAdActionsYesterday(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, AdActionsYesterday)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetAdActionsMonth(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, AdActionsMonth)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetAdActionsMonthTotal(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, AdActionsMonthTotal)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetAdActionsLastNHour(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, AdActionsLastNHour)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetCampaignActionsYesterday(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, CampaignActionsYesterday)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetCampaignActionsDBYesterday(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, CampaignActionsDBYesterday)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetAdActionsDBYesterday(ctx context.Context, item *model.FrameItem) *ad.AdActionStatisticMetric {
	adActionsToday1, ok := item.GetMap(ctx, AdActionsDBYesterday)
	if ok {
		adActionsToday2, ok := adActionsToday1.(*ad.AdActionStatisticMetric)
		if ok {
			return adActionsToday2
		}
	}
	return nil
}

func GetFollowTopicIDs(ctx context.Context, user *model.FrameUser) []int32 {
	t1, ok := user.DataMap().GetMap(ctx, FollowTopicIDs)
	if ok {
		t2, _ := t1.([]int32)
		return t2
	}
	return []int32{}
}

func GetOcpxGoalString(ctx context.Context, item *model.FrameItem) *string {
	ocpxGoal, ok := item.GetInt32(ctx, OcpxGoal)
	if ok {
		switch ocpxGoal {
		case 0:
			s := "DEFAULT"
			return &s
		case 1:
			s := "ACTIVATE"
			return &s
		case 2:
			s := "INSTALL_SUCCESS"
			return &s
		case 3:
			s := "CALL"
			return &s
		case 4:
			s := "SUBMIT"
			return &s
		case 5:
			s := "PAGE_VIEW"
			return &s
		case 6:
			s := "BUY"
			return &s
		case 7:
			s := "OTHER"
			return &s
		case 8:
			s := "REGED"
			return &s
		case 9:
			s := "PAYMENT"
			return &s
		case 10:
			s := "EFFECTIVE_CONSULT"
			return &s
		case 11:
			s := "WX_FOLLOW"
			return &s
		}
	}
	return nil
}

func GetCommercialCategoryInterests(ctx context.Context, item *model.FrameItem, key string) []*ad.InterestItem {
	m1, ok := item.GetMap(ctx, plutusModel.TagFeature)
	res := make([]*ad.InterestItem, 0, 5)
	if !ok {
		return res
	}
	m2, ok := m1.(*tag_core.ObjectProfile)
	if !ok {
		return res
	}
	if m2 == nil || m2.Tags == nil {
		return res
	}
	value, ok := m2.Tags[key]
	if !ok {
		return res
	}
	if value == nil {
		return res
	}
	for _, v1 := range value.GetTagItems() {
		for _, v2 := range v1.GetTagValueInfos() {
			id := v2.GetTagMeta().GetMetaCode()
			score := v2.GetTagMeta().GetScore()
			if id == 0 || score == 0 {
				continue
			}
			idString := strconv.FormatInt(int64(id), 10)
			res = append(res, &ad.InterestItem{
				Id:    &idString,
				Score: &score,
			})
		}
	}
	return res
}

func GetUserLastConvs(ctx context.Context, user *model.FrameUser) *ad.UserLastConvs {
	t1, ok := user.DataMap().GetMap(ctx, UserLastConvs)
	if ok {
		t2, _ := t1.(*ad.UserLastConvs)
		return t2
	}
	return nil
}

func GetUserLastClicksProduct(ctx context.Context, user *model.FrameUser) *ad.UserLastClicksProduct {
	t1, ok := user.DataMap().GetMap(ctx, UserLastClicksProduct)
	if ok {
		t2, _ := t1.(*ad.UserLastClicksProduct)
		return t2
	}
	return nil
}

func GetVideoIDHorizontal(ctx context.Context, item *model.FrameItem) int64 {
	a, ok := item.GetInt64(ctx, VideoIDHorizontal)
	if ok {
		return a
	}
	return 0
}

func GetVideoIDVertical(ctx context.Context, item *model.FrameItem) int64 {
	a, ok := item.GetInt64(ctx, VideoIDVertical)
	if ok {
		return a
	}
	return 0
}

func GetHorizontalVideoInfo(ctx context.Context, item *model.FrameItem) *ad.VideoMeta {
	t1, ok := item.GetMap(ctx, HorizontalVideoInfo)
	if ok {
		t2, ok := t1.(*ad.VideoMeta)
		if ok {
			return t2
		}
	}
	return nil
}

func GetVerticalVideoInfo(ctx context.Context, item *model.FrameItem) *ad.VideoMeta {
	t1, ok := item.GetMap(ctx, VerticalVideoInfo)
	if ok {
		t2, ok := t1.(*ad.VideoMeta)
		if ok {
			return t2
		}
	}
	return nil
}

func GetTextThemeShortTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextThemeShortTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextThemeLongTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextThemeLongTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextBayesSecondRealtimeProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextBayesSecondRealtimeProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextBayesFirstRealtimeProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextBayesFirstRealtimeProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextBayesSecondShortTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextBayesSecondShortTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextBayesFirstShortTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextBayesFirstShortTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextBayesSecondLongTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextBayesSecondLongTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextBayesFirstLongTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextBayesFirstLongTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextInterestWordShortTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextInterestWordShortTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextInterestWordLongTermProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextInterestWordLongTermProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextRealtimeAiTopicV2ProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextRealtimeAiTopicV2ProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetTextLongTermAiTopicV2ProductNameCross(ctx context.Context, item *model.FrameItem) []string {
	t1, ok := item.GetMap(ctx, TextLongTermAiTopicV2ProductNameCross)
	if ok {
		t2, ok := t1.([]string)
		if ok {
			return t2
		}
	}
	return make([]string, 0)
}

func GetUserGameClick3d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameClick3d, ok := user.DataMap().GetInt32(ctx, UserGameClick3d)
	if ok {
		return UserGameClick3d
	}
	return 0
}

func GetUserGameClick7d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameClick7d, ok := user.DataMap().GetInt32(ctx, UserGameClick7d)
	if ok {
		return UserGameClick7d
	}
	return 0
}

func GetUserGameClick30d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameClick30d, ok := user.DataMap().GetInt32(ctx, UserGameClick30d)
	if ok {
		return UserGameClick30d
	}
	return 0
}

func GetUserGameClick60d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameClick60d, ok := user.DataMap().GetInt32(ctx, UserGameClick60d)
	if ok {
		return UserGameClick60d
	}
	return 0
}

func GetUserGameInteraction3d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameInteraction3d, ok := user.DataMap().GetInt32(ctx, UserGameInteraction3d)
	if ok {
		return UserGameInteraction3d
	}
	return 0
}

func GetUserGameInteraction7d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameInteraction7d, ok := user.DataMap().GetInt32(ctx, UserGameInteraction7d)
	if ok {
		return UserGameInteraction7d
	}
	return 0
}

func GetUserGameInteraction30d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameInteraction30d, ok := user.DataMap().GetInt32(ctx, UserGameInteraction30d)
	if ok {
		return UserGameInteraction30d
	}
	return 0
}

func GetUserGameInteraction60d(ctx context.Context, user *model.FrameUser) int32 {
	UserGameInteraction60d, ok := user.DataMap().GetInt32(ctx, UserGameInteraction60d)
	if ok {
		return UserGameInteraction60d
	}
	return 0
}

func GetPayScore(ctx context.Context, item *model.FrameItem) float64 {
	score, ok := item.GetFloat64(ctx, PayNorm)
	if !ok {
		return 0
	}
	return score
}

func GetRegScore(ctx context.Context, item *model.FrameItem) float64 {
	score, ok := item.GetFloat64(ctx, ConversionReg)
	if !ok {
		return 0
	}
	return score
}

func GetPayMergeProb(ctx context.Context, item *model.FrameItem) float64 {
	score, ok := item.GetFloat64(ctx, PayMerge)
	if !ok {
		return 0
	}
	return score
}

func SetPayMergeProb(ctx context.Context, item *model.FrameItem, score float64) {
	item.SetFloat64(ctx, PayMerge, score)
}

func GetEcpcFactorFinal(ctx context.Context, item *model.FrameItem) float32 {
	score, ok := item.GetFloat32(ctx, EcpcFactorFinal)
	if !ok {
		return 0
	}
	return score
}

func SetEcpcFactorFinal(ctx context.Context, item *model.FrameItem, score float32) {
	item.SetFloat32(ctx, EcpcFactorFinal, score)
}

func GetCaliScore(ctx context.Context, item *model.FrameItem, zoneflag string) float64 {
	score := float64(0)
	ok := false
	switch zoneflag {
	case "zone8":
		score, ok = item.GetFloat64(ctx, Conversion8s)
	case "zone105":
		score, ok = item.GetFloat64(ctx, Conversion105s)
	case "zone30":
		score, ok = item.GetFloat64(ctx, Conversion30s)
	case "zoneNext":
		score, ok = item.GetFloat64(ctx, ConversionNexts)
	case "zone542":
		score, ok = item.GetFloat64(ctx, Conversion542s)
	default:
		score, ok = item.GetFloat64(ctx, Conversion8s)
	}
	if !ok {
		return 0
	}
	return score
}

func SetGF(ctx context.Context, requestCtx *model.FrameRequestContext) {
	newGF := gf.NewGFWithSize(10000, 10000, 10000, 10000)
	requestCtx.DataMap().SetMap(ctx, GF, newGF)
}

func GetGF(ctx context.Context, requestCtx *model.FrameRequestContext) *gf.GF {
	t1, ok := requestCtx.DataMap().GetMap(ctx, GF)
	if ok {
		t2, ok := t1.(*gf.GF)
		if ok {
			return t2
		}
	}
	log.Error(ctx, "GetGF failed")
	return nil
}

type AppInfo struct {
	Space    int32
	Age      int32
	Category string
}

func GetAppInfo(productName string) *AppInfo {
	appInfoMap := map[string]*AppInfo{
		"kimi":      {42, 17, "效率"},
		"Kimi":      {42, 17, "效率"},
		"豆包":        {167, 12, "效率"},
		"明日方舟":      {3300, 12, "策略"},
		"贝壳找房":      {225, 17, "生活"},
		"自如":        {468, 17, "生活"},
		"三国志・战略版":   {1900, 12, "模拟"},
		"牵手":        {240, 17, "社交"},
		"绝区零":       {3700, 17, "角色扮演"},
		"智谱清言":      {44, 12, "效率"},
		"梦幻西游":      {3600, 17, "角色扮演"},
		"剑与远征：启程":   {1500, 12, "角色扮演"},
		"优酷":        {293, 12, "娱乐"},
		"崩坏：星穹铁道":   {3500, 12, "角色扮演"},
		"懂车帝":       {388, 17, "生活"},
		"原神":        {102, 17, "财务"},
		"快手":        {408, 17, "摄影与录像"},
		"三国志幻想大陆":   {3500, 12, "卡牌"},
		"滴答出行":      {376, 17, "旅游"},
		"soul":      {417, 17, "社交"},
		"这就是江湖":     {290, 17, "字谜"},
		"italki":    {211, 4, "教育"},
		"什么值得买":     {191, 4, "购物"},
		"率土之滨":      {2200, 12, "策略"},
		"龙族:卡塞尔之门":  {1900, 12, "卡牌"},
		"壹点灵":       {196, 17, "健康健美"},
		"少女前线2：追放":  {3700, 17, "策略"},
		"永劫无间":      {3700, 9, "动作"},
		"慢慢买":       {52, 17, "购物"},
		"立达标讯":      {21, 4, "商务"},
		"Molica AI": {95, 12, "效率"},
		"万龙觉醒":      {2200, 12, "策略"},
		"三角洲行动":     {3900, 17, "动作"},
	}
	if v, ok := appInfoMap[productName]; ok {
		return v
	}
	return nil
}

var AppTopcMap = map[string][]string{
	"kimi":      {"AI大模型应用", "大模型", "ChatGPT", "人工智能", "AI技术", "kimi", "豆包大模型", "智谱清言", "文心一言", "通义千问"},
	"Kimi":      {"AI大模型应用", "大模型", "ChatGPT", "人工智能", "AI技术", "kimi", "豆包大模型", "智谱清言", "文心一言", "通义千问"},
	"豆包":        {"AI大模型应用", "大模型", "ChatGPT", "人工智能", "AI技术", "kimi", "豆包大模型", "智谱清言", "文心一言", "通义千问"},
	"明日方舟":      {"明日方舟", "塔防游戏", "二次元游戏", "二次元"},
	"贝壳找房":      {"贝壳找房", "租房", "房租", "买房"},
	"自如":        {"自如", "租房", "房租", "合租", "租房网站"},
	"三国志・战略版":   {"三国志・战略版（游戏）", "三国游戏", "三国志（游戏）"},
	"牵手":        {"找对象", "相亲", "相亲话题", "牵手app", "婚恋交友", "恋爱技巧", "恋爱", "探探", "soul"},
	"绝区零":       {"绝区零", "绝区零（游戏）", "米哈游miHoYo", "二次元", "二次元游戏"},
	"智谱清言":      {"AI大模型应用", "大模型", "ChatGPT", "人工智能", "AI技术", "kimi", "豆包大模型", "智谱清言", "文心一言", "通义千问"},
	"梦幻西游":      {"梦幻西游（游戏）", "梦幻西游", "梦幻西游（手游）"},
	"剑与远征：启程":   {"剑与远征（手机游戏）", "莉莉丝科技", "放置类游戏"},
	"优酷":        {},
	"崩坏：星穹铁道":   {"崩坏：星穹铁道（游戏）", "米哈游"},
	"懂车帝":       {"比亚迪", "理想", "小鹏", "蔚来", "鸿蒙智行", "新能源车", "汽车之家"},
	"原神":        {"原神", "角色扮演游戏（RPG）", "米哈游miHoYo", "原神"},
	"快手":        {},
	"三国志幻想大陆":   {"三国志幻想大陆（游戏）", "卡牌游戏", "卡牌", "三国游戏"},
	"滴答出行":      {},
	"soul":      {"找对象", "相亲", "相亲话题", "牵手app", "婚恋交友", "恋爱技巧", "恋爱", "探探", "soul"},
	"这就是江湖":     {"字谜", "休闲游戏"},
	"italki":    {"语言学习", "小语种", "学英语", "外语学习", "italki"},
	"什么值得买":     {},
	"率土之滨":      {"率土之滨", "策略战棋类游戏"},
	"龙族:卡塞尔之门":  {"《龙族》（江南著小说）", "龙族3（书籍）", "龙族IV（书籍）"},
	"壹点灵":       {"心理健康", "心理咨询", "壹点灵"},
	"少女前线2：追放":  {"少女前线2：追放", "射击游戏", "二次元游戏"},
	"永劫无间":      {"永劫无间（游戏）"},
	"慢慢买":       {},
	"立达标讯":      {},
	"Molica AI": {"AI大模型应用", "大模型", "ChatGPT", "人工智能", "AI技术", "kimi", "豆包大模型", "智谱清言", "文心一言", "通义千问"},
	"万龙觉醒":      {"万龙觉醒", "即时战略游戏（RTS）", "莉莉丝科技"},
	"三角洲行动":     {"三角洲行动", "第一人称视角射击游戏（FPS）"},
}

func GetAppTopic(productName string) []string {
	if v, ok := AppTopcMap[productName]; ok {
		return v
	}
	return nil
}

func Float32ArrToString(arr []float32) string {
	arr_str := make([]string, len(arr))
	for i, ele := range arr {
		arr_str[i] = fmt.Sprintf("%f", ele)
	}

	result := strings.Join(arr_str, ",")
	return result
}

func StringToFloat32Arr(s string) []float32 {

	parts := strings.Split(s, ",")

	slice := make([]float32, 0, len(parts))

	for _, part := range parts {

		f, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
		if err != nil {
			return make([]float32, 0)
		}
		slice = append(slice, float32(f))
	}

	return slice
}

func StringToFloat64Arr(s string) []float64 {

	parts := strings.Split(s, ",")

	slice := make([]float64, 0, len(parts))

	for _, part := range parts {

		f, err := strconv.ParseFloat(strings.TrimSpace(part), 32)
		if err != nil {
			return make([]float64, 0)
		}
		slice = append(slice, float64(f))
	}

	return slice
}

func SetCreativeTextEmb(ctx context.Context, item *model.FrameItem, embArr []float32) {
	item.SetMap(ctx, CreativeTextEmb, embArr)
}

func GetCreativeTextEmb(ctx context.Context, item *model.FrameItem) []float32 {
	embArr, ok := item.GetMap(ctx, CreativeTextEmb)
	if ok {
		embArr2, ok := embArr.([]float32)
		if ok {
			return embArr2
		}
	}
	return nil
}

func SetCreativeImageEmb(ctx context.Context, item *model.FrameItem, embArr []float32) {
	item.SetMap(ctx, CreativeImageEmb, embArr)
}

func GetCreativeImageEmb(ctx context.Context, item *model.FrameItem) []float32 {
	embArr, ok := item.GetMap(ctx, CreativeImageEmb)
	if ok {
		embArr2, ok := embArr.([]float32)
		if ok {
			return embArr2
		}
	}
	return nil
}
