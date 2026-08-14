package adx

import (
	"fmt"

	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aescfb"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"github.com/spf13/cast"
)

const (
	openIDTypeIDFA        = 1
	openIDTypeOAID        = 2
	openIDTypeIDFAMD5     = 3
	openIDTypeOAIDMD5     = 4
	openIDTypeHarmonyOAID = 5
)

func decryptOpenid(aesCFB *aescfb.AesCFB, device *modelUser.DeviceInfo, zoneID adzone.AdZoneID, headers map[string]string) {
	switch zoneID {
	case adzone.AdZoneID_ADZONE_MOBILE_QA_ACROSS,
		adzone.AdZoneID_ADZONE_MOBILE_QA_ACROSS2,
		adzone.AdZoneID_ADZONE_MOBILE_QA_BOTTOM:
	default:
		return
	}
	openid := headers["X-Openid"]
	openidType := headers["X-Openid-Type"]
	if openid == "" || openidType == "" {
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.no_device", zoneID))
		return
	}
	deviceID := aesCFB.Decrypt(openid)
	if deviceID == "" {
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.decrypt_faild", zoneID))
		return
	}
	switch cast.ToInt(openidType) {
	case openIDTypeIDFA:
		device.IDFA = deviceID
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.idfa", zoneID))
		addHeader(headers, deviceID, "idfa")
	case openIDTypeOAID:
		device.OAID = deviceID
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.oaid", zoneID))
		addHeader(headers, deviceID, "oaid")
	case openIDTypeIDFAMD5:
		addHeader(headers, deviceID, "idfa_md5")
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.idfa_md5", zoneID))
	case openIDTypeOAIDMD5:
		addHeader(headers, deviceID, "oaid_md5")
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.oaid_md5", zoneID))
	case openIDTypeHarmonyOAID:
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.h_oaid", zoneID))
	default:
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.oneid.%d.other_%s", zoneID, openidType))
	}
}

func addHeader(headers map[string]string, deviceID, deviceType string) {
	headers[deviceType] = deviceID
	headers["device_source"] = "oneid"
	headers["device_source_type"] = deviceType
}
