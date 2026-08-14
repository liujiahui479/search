package ucrta

import (
	"fmt"
	"net/url"
	"sort"
	"strings"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

func deviceIDParam(
	platformType int64,
	deviceIDType int64,
	deviceID string,
	deviceInfo *modelUser.DeviceInfo,
) (paramName, paramValue string) {
	switch platformType {
	case modelContext.PlatformTypeAndroid, modelContext.PlatformHarmonyApp:
		return androidDeviceIDParam(deviceIDType, deviceID, deviceInfo)
	case modelContext.PlatformTypeIOS:
		return iosDeviceIDParam(deviceIDType, deviceID, deviceInfo)
	}
	return "", ""
}

func androidDeviceIDParam(deviceIDType int64, deviceID string, deviceInfo *modelUser.DeviceInfo) (string, string) {
	if deviceInfo != nil && deviceInfo.OAIDMd5 != "" {
		return "oaid_md5", deviceInfo.OAIDMd5
	}
	if deviceInfo != nil && deviceInfo.OAID != "" {
		return "oaid_md5", strings.ToLower(crypto.MD5([]byte(deviceInfo.OAID)))
	}
	if deviceIDType == plutusModel.DeviceIDTypeOAID && deviceID != "" {
		return "oaid_md5", strings.ToLower(crypto.MD5([]byte(deviceID)))
	}
	return "", ""
}

func iosDeviceIDParam(deviceIDType int64, deviceID string, deviceInfo *modelUser.DeviceInfo) (string, string) {

	if deviceInfo != nil && len(deviceInfo.CAIDs) > 0 && deviceInfo.CAIDs[0] != nil && deviceInfo.CAIDs[0].Caid != "" {
		return "caid", deviceInfo.CAIDs[0].Caid
	}
	if deviceIDType == plutusModel.DeviceIDTypeCAID && deviceID != "" {
		return "caid", deviceID
	}

	if deviceInfo != nil && deviceInfo.IDFAMd5 != "" {
		return "idfa_md5", strings.ToLower(deviceInfo.IDFAMd5)
	}
	if deviceInfo != nil && deviceInfo.IDFA != "" {
		return "idfa_md5", strings.ToLower(crypto.MD5([]byte(strings.ToUpper(deviceInfo.IDFA))))
	}
	if deviceIDType == plutusModel.DeviceIDTypeIDFA && deviceID != "" {
		return "idfa_md5", strings.ToLower(crypto.MD5([]byte(strings.ToUpper(deviceID))))
	}
	return "", ""
}

func sign(params map[string]string, secret string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var sb strings.Builder
	sb.WriteString(secret)
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString(params[k])
	}
	sb.WriteString(secret)

	return strings.ToLower(crypto.MD5([]byte(sb.String())))
}

func buildRequestURL(baseURL, channel, deviceParamName, deviceParamValue, secret string, timestamp int64) string {
	tsStr := fmt.Sprintf("%d", timestamp)
	sig := sign(map[string]string{
		deviceParamName: deviceParamValue,
		"timestamp":     tsStr,
	}, secret)

	q := url.Values{}
	q.Set(deviceParamName, deviceParamValue)
	q.Set("timestamp", tsStr)
	q.Set("sign", sig)
	return fmt.Sprintf("%s/%s?%s", baseURL, channel, q.Encode())
}

func constructBidCampaigns(cfg *UCRtaConfig, tasks []string, tokenItem *plutusContext.TokenItem) map[int64]map[int64]*plutusContext.BidStrategy {
	if len(tasks) == 0 {
		return nil
	}
	if cfg == nil || len(cfg.AdvertiserTaskIDs) == 0 {
		return tokenItem.UserCampaigns
	}

	hitTasks := make(map[string]struct{}, len(tasks))
	for _, t := range tasks {
		hitTasks[t] = struct{}{}
	}

	ret := make(map[int64]map[int64]*plutusContext.BidStrategy, len(tokenItem.UserCampaigns))
	for advertiserID, campaigns := range tokenItem.UserCampaigns {
		key := fmt.Sprintf("%d", advertiserID)
		for _, taskID := range cfg.AdvertiserTaskIDs[key] {
			if _, ok := hitTasks[taskID]; ok {
				ret[advertiserID] = campaigns
				break
			}
		}
	}
	if len(ret) == 0 {
		return nil
	}
	return ret
}

func unknownTasks(tasks []string) []string {
	var unknown []string
	for _, t := range tasks {
		if _, ok := knownTasks[t]; !ok {
			unknown = append(unknown, t)
		}
	}
	return unknown
}
