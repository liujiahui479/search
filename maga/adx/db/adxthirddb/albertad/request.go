package albertad

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/turbo/ip"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/launch"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const prefetchSeconds int64 = 3 * 24 * 3600

const (
	iosDefaultOpenSdkVersion       = "1.9.9"
	androidDefaultOpenSdkVersion   = "638058496"
	androidDefaultWechatSdkVersion = "671100725"
)

const (
	defaultAt uint32 = 2
	rtbAt     uint32 = 3
)

var installedApp = map[int64][]string{
	27937369511236: {"com.smile.gifmaker"},
	28219738415816: {"com.kuaishou.nebula"},
}

var thirdAppID = map[int64]map[int64]string{
	1027: {
		1: "5008255",
		2: "5005194",
	},
	1031: {
		1: "dee47a3f",
		2: "f36fb871",
	},
	1035: {
		1: "1109866919",
		2: "1109866913",
	},
	1041: {
		1: "538900001",
		2: "538900002",
	},
	1057: {
		2: "1952644551291174912",
	},
}

type AlbertService struct {
	service       albert.DreamAlbertClient
	appListConfig *map[int64][]string
}

func NewAlbert(service albert.DreamAlbertClient) *AlbertService {
	as := &AlbertService{
		service: service,
	}
	if err := apollo.Monitoring("application", "user_app_list", as.parseUserAPPListConf, &as.appListConfig); err != nil {
		log.Errorf(context.Background(), "monitoring user_app_list: %s", err)
	}
	return as
}

func (a *AlbertService) parseUserAPPListConf(value string) (map[int64][]string, error) {
	var data map[int64][]string
	err := json.Unmarshal([]byte(value), &data)
	return data, err
}

func (a *AlbertService) installedAPPList(dspID, dealID int64, user *model.FrameUser) []string {
	installApp := installedApp[dealID]
	if len(installApp) > 0 {
		return installApp
	}
	if len(user.GetBizUser().InstalledAPPList) == 0 {
		return nil
	}

	if a.appListConfig == nil || len(*a.appListConfig) == 0 {
		return nil
	}

	configAPPList, ok := (*a.appListConfig)[dspID]
	if !ok || len(configAPPList) == 0 {
		return nil
	}

	result := make([]string, 0, len(configAPPList))
	for _, app := range user.GetBizUser().InstalledAPPList {
		if slices.Contains(configAPPList, strings.ToLower(app)) {
			result = append(result, app)
		}
	}
	return result
}

func (a *AlbertService) GetAds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo, timeout int64) (*albert.BidResponse, error) {
	request := a.constructRequest(requestCtx, user, thirdInfo, timeout)
	response, err := a.service.GetAds(ctx, request)
	if requestCtx.GetBizContext().IsDebug && err == nil {
		log.Warnf(ctx, "[DebugInfo] Third %s %d Request:%s", thirdInfo.AdxDsp.Name, thirdInfo.AdxOrder.DealID, json.StructureToJSONString(request))
		log.Warnf(ctx, "[DebugInfo] Third %s %d Response:%s", thirdInfo.AdxDsp.Name, thirdInfo.AdxOrder.DealID, json.StructureToJSONString(response))
	}
	return response, err
}

func (a *AlbertService) constructRequest(requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo, timeout int64) *albert.BidRequest {
	request := &albert.BidRequest{
		RequestId:     requestCtx.GetCommonContext().RequestId(),
		Third:         a.constructRequestThird(thirdInfo, requestCtx.GetBizContext().PlatformType),
		Imps:          a.constructRequestImps(requestCtx, user, thirdInfo),
		Device:        a.constructDevice(requestCtx, user, thirdInfo),
		App:           a.constructApp(requestCtx),
		User:          a.constructUser(user),
		Site:          a.constructSite(thirdInfo, requestCtx.GetBizContext().ContentMeta.AnswerID),
		TMax:          timeout,
		TrafficSource: albert.TrafficSource_TRAFFIC_SOURCE_ZHIHU,
		Debug:         requestCtx.GetBizContext().IsDebug,
	}
	if request.TMax > 0 {
		request.TMax -= 15
	}
	return request
}

func (a *AlbertService) constructSite(thirdInfo *third.ThirdInfo, answerID int64) *albert.Site {
	if !thirdInfo.AdxDsp.Info.IsZhihuDSPFlag() || answerID == 0 {
		return nil
	}
	return &albert.Site{
		AnswerId: strconv.FormatInt(answerID, 10),
	}
}

func (a *AlbertService) constructUser(frameUser *model.FrameUser) *albert.User {
	user := &albert.User{
		UserId: strconv.FormatInt(frameUser.MemberId(), 10),
		Gender: albert.Gender_GENDER_UNKNOWN,
		Age:    uint32(frameUser.GetBizUser().Age),
	}
	switch frameUser.GetBizUser().Gender {
	case modelUser.GenderMale:
		user.Gender = albert.Gender_GENDER_MALE
	case modelUser.GenderFemale:
		user.Gender = albert.Gender_GENDER_FEMALE
	}
	return user
}

func (a *AlbertService) constructApp(requestCtx *model.FrameRequestContext) *albert.App {
	app := &albert.App{
		Name:    "知乎App",
		Version: requestCtx.GetBizContext().ClientVersion,
	}
	isLite := requestCtx.GetBizContext().AppType == modelContext.APPTypeLite
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeIOS:
		app.Bundle = "com.zhihu.ios"
		if isLite {
			app.Bundle = "com.zhihu.ios.lite"
		}
		return app
	case modelContext.PlatformTypeAndroid:
		app.Bundle = "com.zhihu.android"
		if isLite {
			app.Bundle = "com.zhihu.android.lite"
		}
		return app
	case modelContext.PlatformHarmonyApp:
		app.Bundle = "com.zhihu.hmos"
		if isLite {
			return nil
		}
		return app
	}
	return nil
}

func (a *AlbertService) convertOs(platformType int64) albert.OS {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return albert.OS_OS_ANDROID
	case modelContext.PlatformTypeIOS:
		return albert.OS_OS_IOS
	case modelContext.PlatformTypeMacosx:
		return albert.OS_OS_MAX_OS_X
	case modelContext.PlatformTypeWindows:
		return albert.OS_OS_WINDOWS
	case modelContext.PlatformHarmonyApp:
		return albert.OS_OS_HARMONY
	default:
		return albert.OS_OS_UNKNOWN
	}
}

func (a *AlbertService) convertConnectionType(network int64, isPad bool, deviceModel string) albert.ConnectionType {
	switch network {
	case modelContext.NetworkTypeWIFI:
		return albert.ConnectionType_CONNECTION_TYPE_WIFI
	case modelContext.NetworkType2G:
		return albert.ConnectionType_CONNECTION_TYPE_2G
	case modelContext.NetworkType3G:
		return albert.ConnectionType_CONNECTION_TYPE_3G
	case modelContext.NetworkType4G:
		return albert.ConnectionType_CONNECTION_TYPE_4G
	case modelContext.NetworkType5G:
		return albert.ConnectionType_CONNECTION_TYPE_5G
	}
	if isPad || deviceModel == "" {
		return albert.ConnectionType_CONNECTION_TYPE_WIFI
	}
	var version int64
	if s := strings.Split(deviceModel, ","); len(s) > 0 {
		version, _ = strconv.ParseInt(strings.ReplaceAll(s[0], "iPhone", ""), 10, 64)
	}

	switch {
	case version >= 13:
		return albert.ConnectionType_CONNECTION_TYPE_5G
	case version > 0:
		return albert.ConnectionType_CONNECTION_TYPE_4G
	default:
		return albert.ConnectionType_CONNECTION_TYPE_WIFI
	}
}

func (a *AlbertService) convertCarrierType(carrier string) albert.CarrierType {
	operator := modelContext.GetOperator(carrier)
	switch operator {
	case modelContext.OperatorChinaMobile:
		return albert.CarrierType_CARRIER_TYPE_MOBILE
	case modelContext.OperatorChinaUnicom:
		return albert.CarrierType_CARRIER_TYPE_UNICOM
	case modelContext.OperatorChinaTelecom:
		return albert.CarrierType_CARRIER_TYPE_TELECOM
	case modelContext.OperatorChinaTieTong:
		return albert.CarrierType_CARRIER_TYPE_OTHER
	default:
		return albert.CarrierType_CARRIER_TYPE_UNKNOWN
	}
}

func (a *AlbertService) convertDeviceType(deviceType string, platformType int64) albert.DeviceType {
	switch deviceType {
	case "AndroidPhone", "Phone":
		return albert.DeviceType_DEVICE_TYPE_PHONE
	case "Pad":
		return albert.DeviceType_DEVICE_TYPE_PAD
	default:
		switch platformType {
		case modelContext.PlatformTypeMacosx, modelContext.PlatformTypeWindows:
			return albert.DeviceType_DEVICE_TYPE_PC
		}
		return albert.DeviceType_DEVICE_TYPE_UNKNOWN
	}
}

func (a *AlbertService) constructCaid(caidInfo []*modelUser.CaidInfo) []*albert.Caid {
	caids := make([]*albert.Caid, 0, len(caidInfo))
	for _, caid := range caidInfo {
		if caid == nil {
			continue
		}
		caids = append(caids, &albert.Caid{
			Caid:        caid.Caid,
			CaidVersion: caid.Version,
		})
	}
	return caids
}

func (a *AlbertService) constructDevice(requestCtx *model.FrameRequestContext, modelUser *model.FrameUser, thirdInfo *third.ThirdInfo) *albert.Device {
	user := modelUser.GetBizUser()
	bizCtx := requestCtx.GetBizContext()
	idfa, idfaMD5 := a.getIDFA(requestCtx, modelUser, thirdInfo.AdxDsp.IsTanxDSP())
	platformType := requestCtx.GetBizContext().PlatformType
	device := &albert.Device{
		Ua:             bizCtx.UserAgent,
		Os:             a.convertOs(platformType),
		Carrier:        a.convertCarrierType(user.DeviceInfo.CarrierCode),
		DeviceType:     a.convertDeviceType(user.DeviceInfo.DeviceType, platformType),
		Caids:          a.constructCaid(user.DeviceInfo.CAIDs),
		Idfa:           idfa,
		IdfaMd5:        idfaMD5,
		OsVersion:      user.DeviceInfo.OsVersion,
		Make:           user.DeviceInfo.Brand,
		Model:          user.DeviceInfo.Model,
		Imei:           user.DeviceInfo.IMEI,
		ImeiMd5:        user.DeviceInfo.IMEIMd5,
		Aaid:           user.DeviceInfo.AAID,
		Oaid:           user.DeviceInfo.OAID,
		OaidMd5:        user.DeviceInfo.OAIDMd5,
		AndroidId:      user.DeviceInfo.AndroidID,
		AndroidIdMd5:   user.DeviceInfo.AndroidIDMd5,
		HmsVersion:     user.DeviceInfo.VerCodeOfHMS,
		AgVersion:      user.DeviceInfo.VerCodeOfAG,
		Mac:            user.DeviceInfo.MAC,
		MacMd5:         user.DeviceInfo.MACMd5,
		Disk:           user.DeviceInfo.Disk,
		Memory:         user.DeviceInfo.Memory,
		HardwareModel:  user.DeviceInfo.HardwareModel,
		UpdateTime:     user.DeviceInfo.UpdateMark,
		BootTime:       user.DeviceInfo.BootMark,
		DeviceNameMd5:  user.DeviceInfo.DeviceNameMd5,
		Country:        user.DeviceInfo.CountryCode,
		Machine:        user.DeviceInfo.Machine,
		Language:       user.DeviceInfo.Language,
		TimeZone:       user.DeviceInfo.TimeZone,
		ScreenWidth:    a.constructScreen(user.DeviceInfo.ScreenWidth),
		ScreenHeight:   a.constructScreen(user.DeviceInfo.ScreenHeight),
		InstalledApp:   a.installedAPPList(thirdInfo.AdxDsp.ID, thirdInfo.AdxOrder.DealID, modelUser),
		InitTime:       user.DeviceInfo.DeviceInitTime,
		PaidUpdateTime: user.DeviceInfo.SysFileTime,
		PaidBootTime:   user.DeviceInfo.BootTime,
	}
	if requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeIOS {
		device.Paid = fmt.Sprintf("%s-%s-%s", crypto.MD5([]byte(user.DeviceInfo.DeviceInitTime)), crypto.MD5([]byte(user.DeviceInfo.SysFileTime)), crypto.MD5([]byte(user.DeviceInfo.BootTime)))
	}
	if ip.IsIPv6(bizCtx.UserIP) {
		device.Ipv6 = bizCtx.UserIP
	} else {
		device.Ip = bizCtx.UserIP
	}
	if thirdInfo.AdxDsp.ID == adxdsp.DspIDYouLianghui && a.isWechatOpenSdkZone(bizCtx.ZoneID) {
		switch device.Os {
		case albert.OS_OS_IOS:
			device.WechatInstalled = true
			device.OpenSdkVersion = iosDefaultOpenSdkVersion
		case albert.OS_OS_ANDROID:
			device.OpenSdkVersion = androidDefaultOpenSdkVersion
			device.WechatSdkVersion = androidDefaultWechatSdkVersion
		}
	}
	device.ConnectionType = a.convertConnectionType(user.DeviceInfo.Network, device.DeviceType == albert.DeviceType_DEVICE_TYPE_PAD, device.Model)

	return device
}

func (a *AlbertService) getIDFA(requestCtx *model.FrameRequestContext, user *model.FrameUser, isTanx bool) (string, string) {
	device := user.GetBizUser().DeviceInfo
	if !isTanx {
		return device.IDFA, device.IDFAMd5
	}
	if requestCtx.GetBizContext().Headers["IDFA_SRC"] == "du" {
		return "", ""
	}
	if device.IDFA == "" {
		return "", ""
	}
	return device.IDFA, strings.ToUpper(crypto.MD5(byteconv.StringToBytes(device.IDFA)))
}

func (a *AlbertService) constructRequestThird(thirdInfo *third.ThirdInfo, platformType int64) *albert.Third {
	request := &albert.Third{
		DspId:     thirdInfo.AdxDsp.ID,
		DspName:   thirdInfo.AdxDsp.Name,
		DspAppId:  thirdAppID[thirdInfo.AdxDsp.ID][platformType],
		DspZoneId: thirdInfo.AdxOrder.GetThirdZID(),
		ZhihuFlag: thirdInfo.AdxDsp.Info.IsZhihuDSPFlag(),
	}
	if request.DspZoneId == "" && thirdInfo.AdxThirdAdZone != nil {
		request.DspZoneId = thirdInfo.AdxThirdAdZone.ThZoneID
	}
	return request
}

func (a *AlbertService) constructRequestImps(requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) []*albert.Imp {
	zoneID := requestCtx.GetBizContext().ZoneID
	if thirdInfo.PDBThird != nil && thirdInfo.PDBThird.DarkZone != 0 {
		zoneID = int64(thirdInfo.PDBThird.DarkZone)
	}

	reqCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	width, height := a.constructSize(requestCtx, user, thirdInfo)
	imp := &albert.Imp{
		AdCount:      1,
		Id:           thirdInfo.SessionID,
		Width:        width,
		Height:       height,
		TagId:        strconv.FormatInt(thirdInfo.AdxOrder.DealID, 10),
		AdZoneId:     strconv.FormatInt(zoneID, 10),
		AdType:       a.constructAdType(zoneID),
		BidFloor:     a.getBidFloor(requestCtx, thirdInfo),
		IsFullscreen: thirdInfo.ZhiHuTemplate.GetInfo().IsFullScreen(),
		Pmp:          a.constructPMP(thirdInfo.AdxOrder, thirdInfo.AdxDsp.IsTanxDSP()),
	}
	if thirdInfo.AdxDsp.ID == adxdsp.DspIDTTianGong {
		imp.TagId = thirdInfo.AdxOrder.Extension.GetExtensionThirdDealID()
	}
	if !adxCtx.ZhihuAdZone.IsAPP() || thirdInfo.AdxDsp.System == adxdsp.SystemDream {
		imp.Secure = true
	}
	deliveryTimes := a.constructDeliveryTime(thirdInfo, reqCtx.ZoneID, reqCtx.Prefetch)
	if len(deliveryTimes) == 0 {
		return []*albert.Imp{imp}
	}

	if len(deliveryTimes) == 1 {
		imp.DeliveryTime = deliveryTimes[0]
		return []*albert.Imp{imp}
	}

	imps := make([]*albert.Imp, 0, len(deliveryTimes))
	for _, deliveryTime := range deliveryTimes {
		temp := new(albert.Imp)
		*temp = *imp
		temp.DeliveryTime = deliveryTime
		temp.AdCount++
		imps = append(imps, temp)
	}
	return imps
}

func (a *AlbertService) getBidFloor(requestCtx *model.FrameRequestContext, thirdInfo *third.ThirdInfo) int64 {
	pandoraCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if thirdInfo.AdxDsp.IsTanxDSP() {
		if adxModel.IsLaunchPrefetch(requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().Prefetch) {
			return pandoraCtx.AdxAdZone.GetBidFloorPrice(requestCtx.GetBizContext().PlatformType)
		} else {
			return thirdInfo.AdxOrder.GetBidFloor()
		}
	}
	if thirdInfo.AdxOrder.GetSaleType() == adxorder.SaleTypeRTB && thirdInfo.AdxOrder.Price == 0 {
		return adxContext.AdxContext(requestCtx.GetBizContext().Pandora).AdxAdZone.GetBidFloorPrice(requestCtx.GetBizContext().PlatformType)
	}
	return thirdInfo.AdxOrder.Price
}

func (a *AlbertService) constructDeliveryTime(thirdInfo *third.ThirdInfo, zoneID int64, prefetch bool) []int64 {
	if !adxModel.IsLaunchPrefetch(zoneID, prefetch) {
		return nil
	}
	now := time.Now()
	switch thirdInfo.AdxDsp.ID {
	case adxdsp.DspIDTTianGong:
		start := now.Unix()
		if thirdInfo.AdxOrder.DateBegin != nil {
			start = thirdInfo.AdxOrder.DateBegin.Unix()
		}

		if now.Unix()+prefetchSeconds >= start && now.Unix() < start {
			return []int64{time.Unix(start, 0).Unix()}
		}
	case adxdsp.DspIDTanxGlory:
		startDate := *thirdInfo.AdxOrder.DateBegin
		year, month, day := now.Date()
		today := time.Date(year, month, day, 0, 0, 0, 0, now.Location())
		if startDate.Before(today) {
			startDate = today
		}
		deliveryTimes := make([]int64, 0)
		for i, j := startDate, 0; i.Before(*thirdInfo.AdxOrder.DateEnd); i, j = i.Add(24*time.Hour), j+1 {
			deliveryTimes = append(deliveryTimes, i.Unix())
		}
		return deliveryTimes
	}
	return nil
}

func (a *AlbertService) constructPMP(order *adxorder.AdxOrder, isTanx bool) *albert.Pmp {
	deal := a.constructPMPDeal(order, isTanx)
	if deal == nil {
		return nil
	}
	pmp := &albert.Pmp{
		PrivateAuction: 1,
		Deals:          []*albert.Deal{deal},
	}
	return pmp
}

func (a *AlbertService) constructPMPDeal(order *adxorder.AdxOrder, isTanx bool) *albert.Deal {
	pmp := &albert.Deal{
		Id:       strconv.FormatInt(order.DealID, 10),
		BidFloor: order.GetPrice(),
		At:       defaultAt,
	}
	if order.GetSaleType() == adxorder.SaleTypeRTB {
		pmp.At = rtbAt
	}
	if isTanx {
		if order.Extension.GetExtensionThirdDealID() == "" {
			return nil
		}
		pmp.Id = order.Extension.GetExtensionThirdDealID()
		pmp.BidFloor = 0
	}
	return pmp
}

func (a *AlbertService) constructAdType(zoneID int64) albert.AdType {
	switch zoneID {
	case modelZone.AdZoneAppLaunch:
		return albert.AdType_AD_TYPE_LAUNCH
	case modelZone.AdZoneAppRewardTask, modelZone.AdZoneAppRewardWelfare:
		return albert.AdType_AD_TYPE_REWARD_VIDEO
	}
	return albert.AdType_AD_TYPE_FEED
}

func (a *AlbertService) constructSize(requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) (int64, int64) {
	zoneID := requestCtx.GetBizContext().ZoneID
	if thirdInfo.PDBThird != nil && thirdInfo.PDBThird.DarkZone != 0 {
		zoneID = int64(thirdInfo.PDBThird.DarkZone)
		darkImageSize := thirdInfo.ZhiHuTemplate.GetInfo().GetRandImageRatio()
		if darkImageSize != nil {
			return darkImageSize.Width, darkImageSize.Height
		}
	}

	multiImageRatio := thirdInfo.ZhiHuTemplate.GetInfo().GetMultiImageRatio()
	launchSetting := adxContext.AdxContext(requestCtx.GetBizContext().Pandora).LaunchSetting
	if len(multiImageRatio) > 0 && launchSetting != nil {
		selector := launch.NewSizeSelector(multiImageRatio)
		sizeWrapper := selector.GetSize(launchSetting.Size)
		if !thirdInfo.ZhiHuTemplate.GetInfo().IsFullScreen() {
			sizeWrapper = selector.GetSize(launchSetting.HalfSize)
		}
		if sizeWrapper != nil && sizeWrapper.Size != nil && sizeWrapper.Size.Width > 0 && sizeWrapper.Size.Height > 0 {
			return sizeWrapper.Size.Width, sizeWrapper.Size.Height
		}
	}
	var w, h int64
	if thirdInfo.AdxThirdAdZone != nil {
		w, h = thirdInfo.AdxThirdAdZone.Extension.GetWidthHeight()
		if w > 0 && h > 0 {
			return w, h
		}
	}
	if thirdInfo.AdxDsp.IsTanxDSP() {
		return 0, 0
	}
	switch adzone.AdZoneID(zoneID) {
	case adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH:
		w = a.constructScreen(user.GetBizUser().DeviceInfo.ScreenWidth)
		h = a.constructScreen(user.GetBizUser().DeviceInfo.ScreenHeight)
		if w > 0 && h > 0 {
			return w, h
		}
		return launch.DefaultLaunchWidth, launch.DefaultLaunchHeight
	case adzone.AdZoneID_ADZONE_APP_QUESTION_FEED, adzone.AdZoneID_ADZONE_APP_FEED:
		return launch.DefaultFeedWidth, launch.DefaultFeedHeight
	case adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ANSWER, adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ARTICLE:
		return launch.DefaultNextWidth, launch.DefaultNextHeight
	case adzone.AdZoneID_ADZONE_APP_ARTICLE_BOTTOM, adzone.AdZoneID_ADZONE_APP_ANSWER_NEW_BIG:
		return launch.DefaultNextWidth, launch.DefaultNextHeight
	}
	return 0, 0
}

func (a *AlbertService) constructScreen(size string) int64 {
	if size == "" {
		return 0
	}
	v, err := strconv.ParseInt(size, 10, 64)
	if err == nil && v > 0 {
		return v
	}
	return 0
}

func (a *AlbertService) isWechatOpenSdkZone(zoneID int64) bool {
	switch adzone.AdZoneID(zoneID) {
	case adzone.AdZoneID_ADZONE_APP_FEED, adzone.AdZoneID_ADZONE_APP_QUESTION_FEED, adzone.AdZoneID_ADZONE_APP_ANSWER_NEW_BIG, adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH:
		return true
	}
	return false
}
