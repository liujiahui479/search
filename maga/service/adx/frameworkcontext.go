package adx

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/ad_slot_check"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame/consts"
	uuid "github.com/satori/go.uuid"
	"github.com/spf13/cast"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/adxcontext"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/bizcontext"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/bizuser"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/parse"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aescfb"
	"git.in.zhihu.com/ad-engine/turbo/gaodesdk"
)

const (
	topstoryExpTag   = "Fe_advert"
	topstoryExpLower = "fe_advert"
	baggageFlow      = "Baggage-Flow-Tag"
)

func NewFrameworkContext(ctx context.Context, request *assigner_thrift.Request, cityHelper *gaodesdk.CityCodeHelper, aesCFB *aescfb.AesCFB) *model.FrameworkContext {
	frameworkContext := model.NewFrameRequestContext()
	commonRequestContext := frameworkContext.GetCommonContext()

	request.AdPreview = getPreview(request)
	commonRequestContext.SetRequestId(requestID(request.GetSessionID()))
	commonRequestContext.SetServiceName("ad-assigner")
	commonRequestContext.SetSysContext(ctx)

	bizContext := bizcontext.NewBizContext(ctx, request, commonRequestContext.RequestId())
	adxContext := adxcontext.NewAdxContext(request)
	if len(request.Info) == 0 {
		request.Info = make(map[string]string)
	}
	bizContext.Headers = addHeaders(request)
	errLogMsg := fmt.Sprintf("zone_id:%d channelID:%d value:%s flowtype:%s", request.AdZoneID, request.GetChannelID(), request.GetSuger(), request.GetFlowType())
	sugarHeaders, sugarDevice := parse.Suger(ctx, request.GetSuger(), errLogMsg, request.GetSessionID())
	for key, val := range sugarHeaders {
		bizContext.Headers[key] = val
	}
	if sugarDevice.UDID == "" {
		sugarDevice.UDID = bizContext.Headers["X-Udid"]
	}
	if sugarDevice.UDID != "" && bizContext.Headers["udid"] == "" {
		bizContext.Headers["udid"] = sugarDevice.UDID
	}
	appZAHeaders, appZAPlatform := parse.AppZa(request, sugarDevice)
	for key, val := range appZAHeaders {
		bizContext.Headers[key] = val
	}
	if appZAPlatform > 0 {
		bizContext.PlatformType = appZAPlatform
	}
	platformType, os := parse.PlatformFromUserAgent(request.GetUserAgent())
	if bizContext.PlatformType == 0 {
		sugarDevice.OS = os
		bizContext.PlatformType = platformType
	}
	if bizContext.Headers["X-AD-IPV4"] == "(null)" {
		bizContext.Headers["X-AD-IPV4"] = ""
	}
	bizContext.UserIPV4 = strings.TrimSpace(bizContext.Headers["X-AD-IPV4"])
	cityIP := request.GetUserIP()
	if len(bizContext.UserIPV4) > 0 {
		cityIP = bizContext.UserIPV4
	}

	lbsCode, ipCode := cityHelper.Find(request.Info["LBS_CITY_CODE"], cityIP)
	bizContext.Headers["LBS_CITY_CODE"] = lbsCode
	bizContext.Headers["IP_CITY_CODE"] = ipCode
	bizContext.Headers["app_type"] = cast.ToString(bizContext.AppType)
	code := ipCode
	if len(code) == 0 {
		code = lbsCode
	}
	if len(code) > 0 {
		if city, err := strconv.ParseInt(code, 10, 64); err == nil {
			bizContext.CityCode = city
		}
		adxContext.ProvinceCode = bizContext.CityCode / 10000 * 10000
	}
	if request.GetAdZoneID() == adzone.AdZoneID_ADZONE_APP_QUESTION_FEED || request.GetAdZoneID() == adzone.AdZoneID_ADZONE_WEB_OA_FEED {
		pageOffset, pageLimit := parse.ProcessHeaderAdParam(request)
		bizContext.Headers["ad_position"] = strconv.FormatInt(3+pageOffset, 10)
		adxContext.PageOffset = pageOffset
		adxContext.PageLimit = pageLimit
	}
	if bizContext.AppType == modelContext.APPTypeLite {
		bizContext.Headers["zone_id"] = cast.ToString(int64(request.GetAdZoneID()))
		if bizContext.PlatformType == modelContext.PlatformTypeIOS {
			bizContext.BundleID = "com.zhihu.ios.lite"
		} else if bizContext.PlatformType == modelContext.PlatformTypeAndroid {
			bizContext.BundleID = "com.zhihu.android.lite"
		}
	}

	decryptOpenid(aesCFB, sugarDevice, request.AdZoneID, bizContext.Headers)

	bizContext.Pandora = adxContext
	frameworkContext.SetBizContext(bizContext)

	frameworkUser, ok := commonRequestContext.GetLogicData(consts.User_key).(*model.FrameUser)
	if !ok {
		log.Fatal(context.Background(), "zagModel类型转换失败.")
	}

	bizUser := bizuser.NewBizUser(request, sugarDevice)
	frameworkUser.SetMemberId(request.GetUserID())
	frameworkUser.SetMemberHashId(request.GetMemberHashID())
	frameworkUser.SetBizUser(bizUser)
	frameworkUser.SetClientId(bizUser.DeviceInfo.UDID)

	return model.NewFrameworkContext(frameworkContext)
}

func NewAdSlotCheckFrameworkContext(ctx context.Context, request *ad_slot_check.CheckAdSlotRequest) *model.FrameworkContext {
	frameworkContext := model.NewFrameRequestContext()
	commonRequestContext := frameworkContext.GetCommonContext()

	commonRequestContext.SetRequestId(uuid.NewV4().String())
	commonRequestContext.SetServiceName("ad-assigner-ad-slot-check")
	commonRequestContext.SetSysContext(ctx)

	positionID := request.GetPositionID()
	var zoneID int64
	var adSlotPositions []int64
	if positionID != "" {
		if id, err := strconv.ParseInt(positionID, 10, 64); err == nil {
			zoneID = id
			adSlotPositions = []int64{id}
		}
	}

	frameworkContext.SetBizContext(&modelContext.Context{
		Pandora: &adxModel.Context{
			SafeDeliverInfo: adxModel.NewSafeRequestLog(),
		},
		Headers:         map[string]string{},
		ZoneID:          zoneID,
		ClientVersion:   request.GetClientVersion(),
		AdSlotPositions: adSlotPositions,
	})

	frameworkUser, ok := commonRequestContext.GetLogicData(consts.User_key).(*model.FrameUser)
	if !ok {
		log.Fatal(context.Background(), "zagModel类型转换失败.")
	}
	frameworkUser.SetMemberId(request.GetMemberID())
	frameworkUser.SetBizUser(&modelUser.User{
		DeviceInfo: &modelUser.DeviceInfo{},
	})

	return model.NewFrameworkContext(frameworkContext)
}

func requestID(pvID string) string {
	if pvID != "" {
		return pvID
	}
	return uuid.NewV4().String()
}

func addHeaders(request *assigner_thrift.Request) map[string]string {
	v, ok := request.Info[topstoryExpTag]
	if ok {
		request.Info[topstoryExpLower] = v
	}
	if v, ok = request.GetInfo()[baggageFlow]; ok {
		request.Info[strings.ToLower(baggageFlow)] = v
	}
	request.Info = parse.ProcessHeaderXAD(request.Info)
	return request.Info
}

func getPreview(request *assigner_thrift.Request) *string {
	if request.GetAdPreview() != "" {
		return request.AdPreview
	}
	if len(request.GetInfo()) == 0 {
		return nil
	}
	if p := request.GetInfo()["X-Ad-Preview"]; p != "" {
		return &p
	}
	if p := request.GetInfo()["x-ad-preview"]; p != "" {
		return &p
	}
	return nil
}
