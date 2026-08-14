package mau

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"

	uuid "github.com/satori/go.uuid"
)

type RedisRequest struct {
	MemberID        string `json:"member_id"`
	ClientID        string `json:"za_client_id"`
	OS              string `json:"os"`
	IDFA            string `json:"idfa"`
	IP              string `json:"ip"`
	UA              string `json:"ua"`
	NetworkType     string `json:"network_type"`
	CAID            string `json:"caid"`
	CAID2           string `json:"caid2"`
	DeviceModel     string `json:"device_model"`
	OSRelease       string `json:"os_release"`
	ClientVersion   string `json:"client_version"`
	ClientCode      string `json:"client_code"`
	ScreenHeight    string `json:"screen_height"`
	ScreenWidth     string `json:"screen_width"`
	DeviceType      string `json:"device_type"`
	Manufacturer    string `json:"manufacturer"`
	NetworkOperator string `json:"network_operator"`
	CityCode        string `json:"city_code"`
	OAID            string `json:"oaid"`
	AndroidID       string `json:"android_id"`
	IMEI            string `json:"imei"`
}

func NewRedisRequest() *RedisRequest {
	return &RedisRequest{}
}

func (rr *RedisRequest) ToAssignerRequest(ctx context.Context, memberID string, bytes []byte) *assigner_engine_thrift.Request {
	if len(bytes) == 0 {
		return nil
	}

	if !rr.parse(ctx, memberID, bytes) {
		return nil
	}

	return rr.constructAssignerRequest()
}

func (rr *RedisRequest) constructAssignerRequest() *assigner_engine_thrift.Request {
	req := assigner_engine_thrift.NewRequest()
	req.Info = make(map[string]string, 16)

	req.PvID = typeconv.ToPointer(uuid.NewV4().String())
	req.AdZoneID = typeconv.ToPointer(int64(zone.AdZoneMAU))
	req.UserID = typeconv.ToPointer(rr.MemberID)
	req.Info["UDID"] = rr.ClientID
	req.Info["OS"] = rr.OS
	req.Info["IDFA"] = rr.IDFA
	req.UserIP = rr.IP
	req.UserAgent = rr.UA
	req.Network = rr.constructAssignerRequestNetwork(rr.NetworkType)
	req.Info["CAID1"], req.Info["CAID_VERSION1"] = rr.constructAssignerRequestCAID(rr.CAID)
	req.Info["CAID2"], req.Info["CAID_VERSION2"] = rr.constructAssignerRequestCAID(rr.CAID2)
	req.Info["MODEL"] = rr.DeviceModel
	req.Info["RELEASE"] = rr.OSRelease
	req.Version = typeconv.ToPointer(rr.ClientVersion)
	req.Info["VERSIONCODE"] = rr.ClientCode
	req.Info["WIDTH"] = rr.ScreenWidth
	req.Info["HEIGHT"] = rr.ScreenHeight
	req.Info["DEVICETYPE"] = rr.DeviceType
	req.Info["BRAND"] = rr.Manufacturer
	req.Info["OPERATORTYPE"] = rr.NetworkOperator
	req.Info["IP_CITY_CODE"] = rr.CityCode
	req.Info["OAID"] = rr.OAID
	req.Info["ANDROID_ID"] = rr.AndroidID
	req.Info["IMEI"] = rr.IMEI
	req.PlatformType = rr.constructAssignerRequestPlatform(rr.OS)
	return req
}

func (rr *RedisRequest) constructAssignerRequestCAID(caid string) (id string, version string) {
	fields := strings.Split(caid, "_")
	if len(fields) != 2 {
		return "", ""
	}
	return fields[0], fields[1]
}

func (rr *RedisRequest) constructAssignerRequestNetwork(network string) *assigner_engine_thrift.NetWork {
	nw := assigner_engine_thrift.NetWork_DEFAULT
	switch network {
	case "1":
		nw = assigner_engine_thrift.NetWork_WIFI
	case "2":
		nw = assigner_engine_thrift.NetWork_G2
	case "3":
		nw = assigner_engine_thrift.NetWork_G3
	case "4":
		nw = assigner_engine_thrift.NetWork_G4
	case "5":
		nw = assigner_engine_thrift.NetWork_G5
	}
	return assigner_engine_thrift.NetWorkPtr(nw)
}

func (rr *RedisRequest) constructAssignerRequestPlatform(os string) *assigner_engine_thrift.PlatformType {
	pf := assigner_engine_thrift.PlatformType_DEFAULT
	if strings.EqualFold(os, "ios") {
		pf = assigner_engine_thrift.PlatformType_IOS
	} else if strings.EqualFold(os, "android") {
		pf = assigner_engine_thrift.PlatformType_ANDROID
	}
	return assigner_engine_thrift.PlatformTypePtr(pf)
}

func (rr *RedisRequest) parse(ctx context.Context, memberID string, bytes []byte) bool {
	if e := json.Unmarshal(bytes, rr); e != nil {
		statsd.Increment(fmt.Sprintf(mauErrorBucket, "parse_request"))
		log.Errorf(ctx, "mau: parse redis request error [%s]%s[%s]", memberID, e.Error(), string(bytes))
		return false
	}
	rr.MemberID = memberID
	return true
}
