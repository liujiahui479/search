package tracklog

import (
	"fmt"
	"strconv"
	"time"

	uuid "github.com/satori/go.uuid"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type RealLog struct {
	ActionType    string `json:"action_type"`
	AdZoneID      string `json:"ad_zone_id"`
	BusinessUnit  string `json:"business_unit"`
	ClientVersion string `json:"client_version"`
	Hour          string `json:"hour"`
	IP            string `json:"ip"`
	IPV4          string `json:"ip_v4"`
	Platform      string `json:"platform"`
	RequestID     string `json:"request_id"`
	SessionID     string `json:"session_id"`
	TimeStamp     string `json:"time_stamp"`
	UID           string `json:"uid"`
	ZaRequestID   string `json:"za_request_id"`
}

func NewRealLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, businessUnit string) *RealLog {
	modelCtx := requestCtx.GetBizContext()
	device := user.GetBizUser().DeviceInfo
	now := time.Now()
	actionType := ActionTypeEntrance
	if modelCtx.IsBaggageFlow {
		actionType = fmt.Sprintf("ft_%s", actionType)
	}
	return &RealLog{
		ActionType:    ActionTypeEntrance,
		AdZoneID:      strconv.FormatInt(modelCtx.ZoneID, 10),
		BusinessUnit:  businessUnit,
		ClientVersion: modelCtx.ClientVersion,
		Hour:          now.In(time.FixedZone("CST", 8*60*60)).Format("15"),
		IP:            modelCtx.UserIP,
		IPV4:          modelCtx.UserIPV4,
		Platform:      device.OS,
		RequestID:     requestCtx.GetCommonContext().RequestId(),
		SessionID:     requestCtx.GetCommonContext().RequestId(),
		TimeStamp:     strconv.FormatInt(now.UnixMilli(), 10),
		UID:           uuid.NewV4().String(),
		ZaRequestID:   modelCtx.Headers["upstream_request_id"],
	}
}
