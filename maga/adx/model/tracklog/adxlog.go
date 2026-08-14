package tracklog

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	uuid "github.com/satori/go.uuid"
	"github.com/spf13/cast"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type AdxLog struct {
	ActionType      string `json:"action_type" short:"at,encrypt"`
	AdZoneID        string `json:"ad_zone_id" short:"az,encrypt"`
	SessionID       string `json:"session_id" short:"si,encrypt"`
	LoginUserID     string `json:"login_user_id" short:"lu,encrypt"`
	UserTrackID     string `json:"user_track_id" short:"ut,encrypt"`
	DealID          string `json:"deal_id" short:"di,encrypt"`
	DspID           string `json:"dsp_id" short:"dspi,encrypt"`
	ThirdCreativeID string `json:"-" short:"ci,encrypt"`
	IndustryID      string `json:"-" short:"idi,encrypt"`
	Cost            string `json:"cost" short:"co,encrypt"`
	TemplateID      string `json:"template_id" short:"tpt,encrypt"`
	AdID            string `json:"ad_id" short:"aid,encrypt"`
	CreativeID      string `json:"creative_id" short:"zci,encrypt"`
	ADCreativeID    string `json:"ad_creative_id"`
	AdSource        string `json:"ad_source" short:"as,encrypt"`
	SDK             string `json:"-" short:"sdk,encrypt"`
	BidPrice        string `json:"bid_price" short:"bp,encrypt"`
	ClientVersion   string `json:"client_version" short:"cv"`
	TimeStamp       string `json:"time_stamp" short:"ts"`
	Platform        string `json:"platform" short:"pf"`
	AppZa           string `json:"-" short:"za"`
	WinPrice        string `json:"win_price" short:"wp"`
	FlowType        string `json:"flow_type" short:"ft"`
	PVID            string `json:"pv_id"`
	RequestID       string `json:"request_id"`
	PTDate          string `json:"ptdate"`
	OS              string `json:"os"`
	BidStatus       string `json:"bid_status"`
	Hour            string `json:"hour"`
	IP              string `json:"ip"`
	IPV4            string `json:"ip_v4"`
	UserAgent       string `json:"ua"`
	CityCode        string `json:"city_code"`
	VIPType         string `json:"vip_type"`
	Scroll          string `json:"scroll"`
	EventType       string `json:"event_type"`
	Referer         string `json:"referer"`
	QuestionID      string `json:"question_id"`
	AnswerID        string `json:"answer_id"`
	UUID            string `json:"uid"`
	NetworkType     string `json:"network_type"`
	OAID            string `json:"oaid"`
	IdfaImei        string `json:"idfa_imei"`
	OAIDH           string `json:"oaid2"`
	IDFV            string `json:"idfv"`
	IDFA            string `json:"idfa"`
	IMEI            string `json:"imei"`
	AndroidID       string `json:"android_id"`
	MAC             string `json:"mac"`
	OSRelease       string `json:"os_release"`
	DeviceType      string `json:"device_type"`
	Brand           string `json:"manufacturer"`
	DeviceModel     string `json:"device_model"`
	ScreenWidth     string `json:"screen_width"`
	ScreenHeight    string `json:"screen_height"`
	OperatorType    string `json:"operator_type"`
	ZaClientID      string `json:"za_client_id"`
	ClientCode      string `json:"client_code"`
	LngLat          string `json:"lng_lat"`
	LngLatTime      string `json:"lng_lat_time"`
	ZaRequestID     string `json:"za_request_id"`
	Priority        string `json:"priority"`
	AdType          string `json:"ad_type"`
	Bottom          string `json:"bottom"`
	BrushNum        string `json:"brush_num"`
	InnerTag        string `json:"inner_tag"`
	DebugInfo       string `json:"debug_info" short:"di"`
	Prefetch        string `json:"-" short:"pref"`
	ThirdSimilarID  string `json:"-" short:"tsli"`

	UserIP             string `json:"user_ip"`
	ThirdPosID         string `json:"third_pos_id"`
	CampaignID         string `json:"campaign_id"`
	PartyID            string `json:"party_id"`
	AnimateStyle       string `json:"animate_style" short:"anis"`
	APPPackageName     string `json:"app_package_name"`
	APPType            string `json:"app_type" short:"atp"`
	RewardCampaignID   string `json:"-" short:"rcpid,encrypt"`
	RewardProductName  string `json:"-" short:"rpn,encrypt"`
	RewardCount        string `json:"-" short:"rc,encrypt"`
	IsCache            string `json:"is_cache_creative"`
	InstallPackage     string `json:"install_package"`
	RealInstallPackage string `json:"real_install_package"`
}

func NewAdxLog(actionType string, requestCtx *model.FrameRequestContext, user *model.FrameUser) *AdxLog {
	modelCtx := requestCtx.GetBizContext()
	device := user.GetBizUser().DeviceInfo
	now := time.Now()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if modelCtx.IsBaggageFlow {
		actionType = fmt.Sprintf("ft_%s", actionType)
	}
	tl := &AdxLog{
		ActionType:    actionType,
		AdZoneID:      strconv.FormatInt(modelCtx.ZoneID, 10),
		SessionID:     requestCtx.GetCommonContext().RequestId(),
		RequestID:     requestCtx.GetCommonContext().RequestId(),
		UUID:          uuid.NewV4().String(),
		TimeStamp:     strconv.FormatInt(now.UnixMilli(), 10),
		NetworkType:   modelContext.GetNetworkStr(device.Network),
		PTDate:        now.In(time.FixedZone("CST", 8*60*60)).Format("2006-01-02"),
		Hour:          now.In(time.FixedZone("CST", 8*60*60)).Format("15"),
		IP:            modelCtx.UserIP,
		IPV4:          modelCtx.UserIPV4,
		UserAgent:     modelCtx.UserAgent,
		CityCode:      strconv.FormatInt(modelCtx.CityCode, 10),
		Platform:      device.OS,
		Scroll:        modelCtx.Scroll,
		EventType:     getStartType(modelCtx.StartType),
		LoginUserID:   strconv.FormatInt(user.MemberId(), 10),
		UserTrackID:   user.GetBizUser().UserTrackID,
		ClientVersion: modelCtx.ClientVersion,
		Referer:       modelCtx.Referer,
		AnswerID:      strconv.FormatInt(modelCtx.ContentMeta.AnswerID, 10),
		QuestionID:    strconv.FormatInt(modelCtx.ContentMeta.QuestionID, 10),
		FlowType:      adxCtx.FlowType,
		ZaRequestID:   modelCtx.Headers["upstream_request_id"],
		OAIDH:         modelCtx.Headers["OAID_H"],
		IDFV:          modelCtx.Headers["IDFV"],
		IDFA:          device.IDFA,
		IMEI:          device.IMEI,
		AndroidID:     device.AndroidID,
		MAC:           device.MAC,
		OS:            device.OS,
		OSRelease:     device.OsVersion,
		DeviceType:    device.DeviceType,
		Brand:         device.Brand,
		DeviceModel:   device.Model,
		ScreenWidth:   device.ScreenWidth,
		ScreenHeight:  device.ScreenHeight,
		OperatorType:  device.CarrierCode,
		ZaClientID:    device.UDID,
		OAID:          device.OAID,
		ClientCode:    device.VersionCode,
		BrushNum:      modelCtx.Headers["feed_page_number"],
		DebugInfo:     cast.ToString(modelCtx.UserBrushNum),
		APPType:       cast.ToString(modelCtx.AppType),
	}
	if requestCtx.GetBizContext().ZoneID == zone.AdZoneAppFollowFeed {
		tl.BrushNum = cast.ToString(adxCtx.StartIndex)
	}
	if user.GetBizUser().VIPType != nil {
		tl.VIPType = strconv.FormatInt(int64(typeconv.ToValue(user.GetBizUser().VIPType)), 10)
	} else {
		tl.VIPType = "0"
	}
	lng := modelCtx.Headers["COORD_LNG"]
	lat := modelCtx.Headers["COORD_LAT"]
	if lng != "" && lat != "" {
		tl.LngLat = fmt.Sprintf("%s,%s", lng, lat)
		tl.LngLatTime = modelCtx.Headers["COORD_TIMESTAMP"]
	}
	if modelCtx.PlatformType == modelContext.PlatformTypeIOS {
		tl.IdfaImei = device.IDFA
	} else if modelCtx.PlatformType == modelContext.PlatformTypeAndroid {
		tl.IdfaImei = device.IMEI
		tl.OAID = device.OAID
	}
	if actionType == ActionTypeRequest {
		if len(user.GetBizUser().InstalledAPPList) > 0 {
			tl.InstallPackage = strings.Join(user.GetBizUser().InstalledAPPList, ",")
		}
		if len(user.GetBizUser().RealInstalledAPPList) > 0 {
			tl.RealInstallPackage = strings.Join(user.GetBizUser().RealInstalledAPPList, ",")
		}
	}
	return tl
}

func getStartType(startType modelContext.StartType) string {
	if startType == "" {
		return ""
	}
	switch startType {
	case modelContext.StartTypeCold:
		return "cold_start"
	case modelContext.StartTypeWarm:
		return "warm_start"
	}
	return ""
}
