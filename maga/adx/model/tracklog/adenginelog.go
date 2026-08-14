package tracklog

import (
	"fmt"
	"strconv"
	"time"

	uuid "github.com/satori/go.uuid"
	"github.com/spf13/cast"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

type AdEngineTrackLog struct {
	ActionType      string `json:"action_type" short:"at,encrypt"`
	SessionID       string `json:"session_id" short:"si,encrypt"`
	AdZoneID        string `json:"ad_zone_id" short:"az,encrypt"`
	AdID            string `json:"ad_id" short:"aid,encrypt"`
	CampaignID      string `json:"campaign_id" short:"pi,encrypt"`
	DspID           string `json:"-" short:"pid,encrypt"`
	CreativeID      string `json:"creative_id" short:"ci,encrypt"`
	ThirdCreativeID string `json:"third_creative_id" short:"tci,encrypt"`
	ZhiHuDealID     string `json:"deal_id" short:"zdi,encrypt"`
	AdUserID        string `json:"-" short:"au,encrypt"`
	LoginUserID     string `json:"login_user_id" short:"lu,encrypt"`
	TimeStamp       string `json:"time_stamp" short:"ts"`
	UserTrackID     string `json:"user_track_id" short:"ut"`
	Platform        string `json:"platform" short:"pf"`
	AppZa           string `json:"-" short:"za"`
	AdCtr           string `json:"-" short:"ar"`
	ClientVersion   string `json:"client_version" short:"cv"`
	Strategy        string `json:"-" short:"st"`
	Location        string `json:"-" short:"lo"`
	DebugInfo       string `json:"debug_info" short:"di"`
	Sugar           string `json:"-" short:"xs"`
	Network         string `json:"network_type" short:"nt"`
	UserIP          string `json:"user_ip" short:"ui"`
	UserIPV4        string `json:"user_ip_v4" short:"uiv4"`
	CostType        string `json:"-" short:"ct"`
	BrandID         string `json:"-" short:"bi"`
	FlowType        string `json:"flow_type" short:"ft"`
	APPType         string `json:"app_type" short:"atp"`
	PTDate          string `json:"ptdate"`
	Hour            string `json:"hour"`
	UA              string `json:"ua"`
	UUID            string `json:"uid"`
	CityCode        string `json:"city_code"`
	VIPType         string `json:"vip_type"`
	Scroll          string `json:"scroll"`
	EventType       string `json:"event_type"`
	Referer         string `json:"referer"`
	ZaRequestID     string `json:"za_request_id"`
	OAIDH           string `json:"oaid2"`
	IDFV            string `json:"idfv"`
	IDFA            string `json:"idfa"`
	IMEI            string `json:"imei"`
	AndroidID       string `json:"android_id"`
	MAC             string `json:"mac"`
	OS              string `json:"os"`
	OSRelease       string `json:"os_release"`
	DeviceType      string `json:"device_type"`
	Brand           string `json:"manufacturer"`
	DeviceModel     string `json:"device_model"`
	ScreenWidth     string `json:"screen_width"`
	ScreenHeight    string `json:"screen_height"`
	OperatorType    string `json:"operator_type"`
	ZaClientID      string `json:"za_client_id"`
	OAID            string `json:"oaid"`
	ClientCode      string `json:"client_code"`
	IdfaImei        string `json:"idfa_imei"`
	LngLat          string `json:"lng_lat"`
	LngLatTime      string `json:"lng_lat_time"`
	QuestionID      string `json:"question_id"`
	AnswerID        string `json:"answer_id"`
	Priority        string `json:"prority"`
	PartyID         string `json:"party_id"`
	RequestID       string `json:"request_id"`
	PVID            string `json:"pv_id"`
	BrushNum        string `json:"brush_num"`
	IsAsync         string `json:"is_async"`
	Bottom          string `json:"bottom"`
	TargetURL       string `json:"target_url"`
	TimestampMS     string `json:"time_stamp_ms"`
	ImageURL        string `json:"image_url"`
	BrandName       string `json:"brand_name"`
	TrafficSource   string `json:"traffic_source"`
	OcpxGoal        string `json:"ocpx_goal"`
}

func NewAdEngineLog(actionType string, requestCtx *model.FrameRequestContext, user *model.FrameUser) *AdEngineTrackLog {
	modelCtx := requestCtx.GetBizContext()
	device := user.GetBizUser().DeviceInfo
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if modelCtx.IsBaggageFlow {
		actionType = fmt.Sprintf("ft_%s", actionType)
	}
	now := time.Now()
	log := &AdEngineTrackLog{
		ActionType:    actionType,
		AdZoneID:      strconv.FormatInt(modelCtx.ZoneID, 10),
		SessionID:     requestCtx.GetCommonContext().RequestId(),
		RequestID:     requestCtx.GetCommonContext().RequestId(),
		PVID:          requestCtx.GetCommonContext().RequestId(),
		TimeStamp:     strconv.FormatInt(modelCtx.Timestamp.Unix(), 10),
		Network:       modelContext.GetNetworkStr(device.Network),
		PTDate:        now.In(time.FixedZone("CST", 8*60*60)).Format("2006-01-02"),
		Hour:          now.In(time.FixedZone("CST", 8*60*60)).Format("15"),
		UserIP:        modelCtx.UserIP,
		UserIPV4:      modelCtx.UserIPV4,
		UA:            modelCtx.UserAgent,
		BrushNum:      strconv.FormatInt(modelCtx.UserBrushNum, 10),
		UUID:          uuid.NewV4().String(),
		CityCode:      strconv.FormatInt(modelCtx.CityCode, 10),
		Platform:      device.OS,
		Scroll:        modelCtx.Scroll,
		EventType:     string(modelCtx.StartType),
		LoginUserID:   strconv.FormatInt(user.MemberId(), 10),
		UserTrackID:   user.GetBizUser().UserTrackID,
		ClientVersion: modelCtx.ClientVersion,
		Referer:       modelCtx.Referer,
		IsAsync:       strconv.FormatBool(adxCtx.IsAsync),
		FlowType:      adxCtx.FlowType,
		APPType:       cast.ToString(modelCtx.AppType),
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
		DeviceModel:   device.HardwareModel,
		ScreenWidth:   device.ScreenWidth,
		ScreenHeight:  device.ScreenHeight,
		OperatorType:  device.Carrier,
		ZaClientID:    device.UDID,
		OAID:          device.OAID,
		ClientCode:    device.VersionCode,
		DebugInfo:     "tower",
		AnswerID:      strconv.FormatInt(modelCtx.ContentMeta.AnswerID, 10),
		QuestionID:    strconv.FormatInt(modelCtx.ContentMeta.QuestionID, 10),
	}
	if user.GetBizUser().VIPType != nil {
		vipType := *user.GetBizUser().VIPType
		log.VIPType = strconv.FormatInt(int64(vipType), 10)
	}
	lng := modelCtx.Headers["COORD_LNG"]
	lat := modelCtx.Headers["COORD_LAT"]
	if lng != "" && lat != "" {
		log.LngLat = fmt.Sprintf("%s,%s", lng, lat)
		log.LngLatTime = modelCtx.Headers["COORD_TIMESTAMP"]
	}
	if modelCtx.PlatformType == modelContext.PlatformTypeIOS {
		log.IdfaImei = device.IDFA
	} else if modelCtx.PlatformType == modelContext.PlatformTypeAndroid {
		log.IdfaImei = device.IMEI
		log.OAID = device.OAID
	}
	return log
}
