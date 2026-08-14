package zhihurta

import (
	"fmt"
	"strings"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	rta_proto "git.in.zhihu.com/ad-engine/tower/maga/gen-go/rta"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

func constructRequestOS(platformType int64) rta_proto.OSType {
	switch platformType {
	case modelContext.PlatformTypeIOS:
		return rta_proto.OSType_IOS
	case modelContext.PlatformTypeAndroid:
		return rta_proto.OSType_ANDROID
	case modelContext.PlatformTypeMacosx:
		return rta_proto.OSType_MACOSX
	case modelContext.PlatformTypeWindows:
		return rta_proto.OSType_WINDOWS
	}
	return rta_proto.OSType_UNKNOWN_OSType
}

func constructRequestDidType(deviceIDType int64) rta_proto.DidType {
	switch deviceIDType {
	case plutusModel.DeviceIDTypeIDFA:
		return rta_proto.DidType_IDFA
	case plutusModel.DeviceIDTypeIMEI:
		return rta_proto.DidType_IMEI
	case plutusModel.DeviceIDTypeOAID:
		return rta_proto.DidType_OAID
	case plutusModel.DeviceIDTypeANDROIDID:
		return rta_proto.DidType_ANDROIDID
	case plutusModel.DeviceIDTypeCAID:
		return rta_proto.DidType_CAID
	}
	return rta_proto.DidType_DEFAULT_DidType
}

func constructRequestDid(deviceIDType int64, deviceID string) string {
	if deviceID == "" {
		return ""
	}
	switch deviceIDType {
	case plutusModel.DeviceIDTypeIDFA:
		return crypto.MD5([]byte(strings.ToUpper(deviceID)))
	case plutusModel.DeviceIDTypeIMEI, plutusModel.DeviceIDTypeANDROIDID:
		return crypto.MD5([]byte(strings.ToLower(deviceID)))
	case plutusModel.DeviceIDTypeOAID:
		return crypto.MD5([]byte(deviceID))
	default:
		return crypto.MD5([]byte(deviceID))
	}
}

func constructRequestCaids(caids []*modelUser.CaidInfo) []*rta_proto.CaidInfo {
	if len(caids) == 0 {
		return nil
	}

	ret := make([]*rta_proto.CaidInfo, 0, modelUser.CaidLen)
	for _, info := range caids {
		if info != nil {
			ret = append(ret, &rta_proto.CaidInfo{
				Version: info.Version,
				Caid:    info.Caid,
			})
		}
	}
	return ret
}

const ZoneLength = 8

func constructRequestZone(zoneID int64) string {
	ret := crypto.MD5([]byte(fmt.Sprintf("plutus_zone:%d", zoneID)))
	return ret[:ZoneLength]
}

func constructGender(gender int64) rta_proto.Gender {
	switch gender {
	case modelUser.GenderMale:
		return rta_proto.Gender_MALE
	case modelUser.GenderFemale:
		return rta_proto.Gender_FEMALE

	}
	return rta_proto.Gender_UNKNOWN_GENDER
}

func constructBids(userCampaigns map[int64]map[int64]*plutusContext.BidStrategy) []*rta_proto.Bid {
	bids := make([]*rta_proto.Bid, 0, len(userCampaigns))
	for userID, campaignIDMap := range userCampaigns {
		campaignIDs := make([]int64, 0, len(campaignIDMap))
		for campaignID := range campaignIDMap {
			campaignIDs = append(campaignIDs, campaignID)
		}
		bids = append(bids, &rta_proto.Bid{
			UserId:      userID,
			CampaignIds: campaignIDs,
		})
	}
	return bids
}

func constructHeader() map[string]string {
	return map[string]string{
		"Content-Type": "application/x-protobuf",
	}
}

func constructResponseToMap(res *rta_proto.Response, userCampaigns map[int64]map[int64]*plutusContext.BidStrategy) map[int64]map[int64]*plutusContext.BidStrategy {
	if res == nil || res.Code == plutusContext.ResponseCodeAll {
		return userCampaigns
	}
	if res.Code == plutusContext.ResponseCodeNone {
		return nil
	}
	if res.Code != plutusContext.ResponseCodePart {
		return userCampaigns
	}
	return resultToMap(res.Token, res.Result, userCampaigns)
}

func resultToMap(token string, result []*rta_proto.RTAResult, userCampaigns map[int64]map[int64]*plutusContext.BidStrategy) map[int64]map[int64]*plutusContext.BidStrategy {
	ret := make(map[int64]map[int64]*plutusContext.BidStrategy, len(userCampaigns))
	for _, r := range result {
		if r == nil || r.UserId <= 0 {
			continue
		}
		if r.CampaignId == 0 {
			campaigns := userCampaigns[r.UserId]
			campaignStrategy := make(map[int64]*plutusContext.BidStrategy, len(campaigns))
			for campaignID := range campaigns {
				campaignStrategy[campaignID] = &plutusContext.BidStrategy{
					BidWeight: r.BidWeight,
				}
			}
			ret[r.UserId] = campaignStrategy
		} else if r.CampaignId > 0 {
			campaigns, ok := ret[r.UserId]
			if !ok || campaigns == nil {
				campaigns = make(map[int64]*plutusContext.BidStrategy, 1)
				ret[r.UserId] = campaigns
			}
			campaigns[r.CampaignId] = &plutusContext.BidStrategy{
				BidWeight: r.BidWeight,
			}
		}

		if r.BidWeight > 0 {
			statsd.Increment(fmt.Sprintf(rtaBidWeight, token, r.UserId, int64(r.BidWeight*text.N1W)))
		}
	}
	return ret
}
