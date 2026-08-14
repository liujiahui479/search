package ximarta

import (
	"fmt"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	xima_proto "git.in.zhihu.com/ad-engine/tower/maga/gen-go/xima"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

func constructOsType(platformType int64) xima_proto.OsType {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return xima_proto.OsType_ANDROID
	case modelContext.PlatformTypeIOS:
		return xima_proto.OsType_IOS
	}
	return xima_proto.OsType_UNKNOWN_OS
}

func constructDeviceFields(user *model.FrameUser, req *xima_proto.Req) {
	if user == nil {
		return
	}
	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil {
		return
	}

	fillImeiMd5(deviceInfo, req)
	fillOaidMd5(deviceInfo, req)
	fillIdfaMd5(deviceInfo, req)
	fillCaid(deviceInfo, req)

	req.Brand = deviceInfo.Brand
}

func fillImeiMd5(d *modelUser.DeviceInfo, req *xima_proto.Req) {
	if d.IMEIMd5 != "" {
		req.ImeiMd5 = d.IMEIMd5
	} else if d.IMEI != "" {
		req.ImeiMd5 = crypto.MD5([]byte(strings.ToLower(d.IMEI)))
	}
}

func fillOaidMd5(d *modelUser.DeviceInfo, req *xima_proto.Req) {
	if d.OAIDMd5 != "" {
		req.OaidMd5 = d.OAIDMd5
	} else if d.OAID != "" {
		req.OaidMd5 = crypto.MD5([]byte(d.OAID))
	}
}

func fillIdfaMd5(d *modelUser.DeviceInfo, req *xima_proto.Req) {
	if d.IDFAMd5 != "" {
		req.IdfaMd5 = d.IDFAMd5
	} else if d.IDFA != "" {
		req.IdfaMd5 = crypto.MD5([]byte(strings.ToUpper(d.IDFA)))
	}
}

func fillCaid(d *modelUser.DeviceInfo, req *xima_proto.Req) {
	if len(d.CAIDs) > 0 && d.CAIDs[0] != nil {
		req.CurrentCaid = d.CAIDs[0].Caid
	}
	if len(d.CAIDs) > 1 && d.CAIDs[1] != nil {
		req.LastCaid = d.CAIDs[1].Caid
	}
}

func collectRtaIDs(cfg *XimaRtaConfig, tokenItem *plutusContext.TokenItem) []string {
	if cfg == nil || len(cfg.AdvertiserRtaIDs) == 0 {
		return nil
	}
	seen := make(map[string]struct{})
	var rtaIDs []string
	for advertiserID := range tokenItem.UserCampaigns {
		key := fmt.Sprintf("%d", advertiserID)
		for _, rid := range cfg.AdvertiserRtaIDs[key] {
			if _, ok := seen[rid]; !ok {
				seen[rid] = struct{}{}
				rtaIDs = append(rtaIDs, rid)
			}
		}
	}
	return rtaIDs
}

func sign(id string, requestTime int64, channel, secretKey string) string {
	raw := fmt.Sprintf("%s%d%s%s", id, requestTime, channel, secretKey)
	return crypto.MD5([]byte(raw))
}

func constructHeader() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-protobuf",
	}
}

func hasDeviceID(req *xima_proto.Req) bool {
	switch req.OsType {
	case xima_proto.OsType_ANDROID:
		return req.ImeiMd5 != "" || req.Imei != "" || req.OaidMd5 != "" || req.Oaid != ""
	case xima_proto.OsType_IOS:
		return req.IdfaMd5 != "" || req.Idfa != "" || req.CurrentCaid != ""
	}
	return false
}

func constructBidCampaigns(
	cfg *XimaRtaConfig,
	resp *xima_proto.Resp,
	tokenItem *plutusContext.TokenItem,
) map[int64]map[int64]*plutusContext.BidStrategy {
	token := tokenItem.Info.Token
	switch resp.ResultType {
	case xima_proto.Resp_ALL:
		return buildWeightedBidCampaigns(cfg, resp, tokenItem, token, true)
	case xima_proto.Resp_NONE:
		return nil
	case xima_proto.Resp_PART:
		return buildWeightedBidCampaigns(cfg, resp, tokenItem, token, false)
	default:
		return tokenItem.UserCampaigns
	}
}

func buildWeightedBidCampaigns(
	cfg *XimaRtaConfig,
	resp *xima_proto.Resp,
	tokenItem *plutusContext.TokenItem,
	token string,
	includeAll bool,
) map[int64]map[int64]*plutusContext.BidStrategy {
	if cfg == nil {
		return nil
	}

	if len(cfg.AdvertiserRtaIDs) == 0 && !includeAll {
		return tokenItem.UserCampaigns
	}

	rtaWeightMap := make(map[string]float64, len(resp.Result))
	for _, r := range resp.Result {
		if r != nil && r.RtaId != "" {
			rtaWeightMap[r.RtaId] = r.UserWeightFactor
		}
	}

	ret := make(map[int64]map[int64]*plutusContext.BidStrategy, len(tokenItem.UserCampaigns))
	for advertiserID, campaigns := range tokenItem.UserCampaigns {
		key := fmt.Sprintf("%d", advertiserID)
		var bidWeight float64
		hit := false
		for _, rtaID := range cfg.AdvertiserRtaIDs[key] {
			if w, ok := rtaWeightMap[rtaID]; ok {
				hit = true
				if w > bidWeight {
					bidWeight = w
				}
				if w > 0 {
					statsd.Increment(fmt.Sprintf(rtaBidWeightBucket, token, advertiserID, int64(w*text.N1W)))
				}
			}
		}
		if !hit {
			if !includeAll {
				continue
			}
			bidWeight = 1.0
		}

		campaignStrategy := make(map[int64]*plutusContext.BidStrategy, len(campaigns))
		for campaignID := range campaigns {
			campaignStrategy[campaignID] = &plutusContext.BidStrategy{BidWeight: bidWeight}
		}
		ret[advertiserID] = campaignStrategy
	}
	if len(ret) == 0 {
		return nil
	}
	return ret
}

func respCodeToInternal(resp *xima_proto.Resp) int64 {
	if resp.Code != 0 {
		return plutusContext.ResponseCodeOtherError
	}
	switch resp.ResultType {
	case xima_proto.Resp_ALL:
		return plutusContext.ResponseCodeAll
	case xima_proto.Resp_NONE:
		return plutusContext.ResponseCodeNone
	case xima_proto.Resp_PART:
		return plutusContext.ResponseCodePart
	default:
		return plutusContext.ResponseCodeOtherError
	}
}
