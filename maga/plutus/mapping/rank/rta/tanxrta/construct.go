package tanxrta

import (
	"strconv"
	"strings"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/gen-go/tanx"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func constructOS(platformType int64) *tanx.RtaRequest_Device_OsType {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return tanx.RtaRequest_Device_OS_ANDROID.Enum()
	case modelContext.PlatformTypeIOS:
		return tanx.RtaRequest_Device_OS_IOS.Enum()
	case modelContext.PlatformTypeWindows, modelContext.PlatformTypeMacosx:
		return tanx.RtaRequest_Device_OS_PC.Enum()
	default:
		return tanx.RtaRequest_Device_OS_UNKNOWN.Enum()
	}
}

func constructDeviceIDType(deviceIDType int64, deviceID string) (imeiMd5, oaidMd5, idfaMd5 *string) {
	switch deviceIDType {
	case model.DeviceIDTypeIMEI:
		imeiMd5 = typeconv.ToPointer(strings.ToLower(crypto.MD5([]byte(strings.ToLower(deviceID)))))
	case model.DeviceIDTypeOAID:
		oaidMd5 = typeconv.ToPointer(strings.ToLower(crypto.MD5([]byte(deviceID))))
	case model.DeviceIDTypeIDFA:
		idfaMd5 = typeconv.ToPointer(strings.ToLower(crypto.MD5([]byte(strings.ToUpper(deviceID)))))
	}
	return imeiMd5, oaidMd5, idfaMd5
}

func constructPid(platformType int64) *string {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return typeconv.ToPointer(TanxAndroidPID)
	case modelContext.PlatformTypeIOS:
		return typeconv.ToPointer(TanxiOSPID)
	default:
		return typeconv.ToPointer("")
	}
}

func constructAccounts(
	tokenItem *plutusContext.TokenItem,
) []*tanx.Account {
	accounts := make([]*tanx.Account, 0, len(tokenItem.UserCampaigns))
	for userID := range tokenItem.UserCampaigns {
		accounts = append(accounts, &tanx.Account{
			Id: typeconv.ToPointer(cast.ToString(userID)),
		})
	}
	return accounts
}

func constructHeader() map[string]string {
	return map[string]string{
		"Content-Type": "application/octet-stream",
	}
}

func constructBidCampaigns(accounts []*tanx.Account, tokenItem *plutusContext.TokenItem) map[int64]map[int64]*plutusContext.BidStrategy {
	bidCampaigns := make(map[int64]map[int64]*plutusContext.BidStrategy, len(tokenItem.UserCampaigns))

	var userID int64
	var err error
	for _, acoount := range accounts {
		if acoount == nil {
			continue
		}
		userID, err = strconv.ParseInt(acoount.GetId(), 10, 64)
		if err != nil {
			continue
		}
		if compaigns, ok := tokenItem.UserCampaigns[userID]; ok {
			bidCampaigns[userID] = compaigns
		}
	}

	return bidCampaigns
}
