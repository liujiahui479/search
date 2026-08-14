package weiborta

import (
	"net/url"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/gen-go/weibo"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

func (p *WeiboRta) constructOS(platformType int64) string {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return "1"
	case modelContext.PlatformTypeIOS:
		return "2"
	default:
		return ""
	}
}

func (p *WeiboRta) constructDevice(requestCtx *model.FrameRequestContext, user *model.FrameUser) *weibo.Device {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	deviceIDType := pandoraCtx.DeviceIDType
	deviceID := pandoraCtx.DeviceID

	device := &weibo.Device{}
	switch deviceIDType {
	case plutusModel.DeviceIDTypeIMEI:
		device.ImeiMd5 = p.md5Lower(deviceID)
	case plutusModel.DeviceIDTypeOAID:
		device.OaidMd5 = p.md5Lower(deviceID)
	case plutusModel.DeviceIDTypeIDFA:
		device.IdfaMd5 = p.md5Lower(strings.ToUpper(deviceID))
	case plutusModel.DeviceIDTypeCAID:
		device.Caid = p.constructRequestCaids(user)
	}
	return device
}

func (p *WeiboRta) constructRequestCaids(user *model.FrameUser) string {
	if len(user.GetBizUser().DeviceInfo.CAIDs) == 0 {
		return ""
	}
	caidStrings := make([]string, 0, len(user.GetBizUser().DeviceInfo.CAIDs))
	for _, caid := range user.GetBizUser().DeviceInfo.CAIDs {
		caidStrings = append(caidStrings, caid.StringToVersion())
	}
	return url.QueryEscape(strings.Join(caidStrings, ","))
}

func (p *WeiboRta) constructAccounts(tokenItem *plutusContext.TokenItem) []int64 {
	accounts := make([]int64, 0, len(tokenItem.UserCampaigns))
	for userID := range tokenItem.UserCampaigns {
		accounts = append(accounts, userID)
	}
	return accounts
}

func (p *WeiboRta) constructHeader() map[string]string {
	return map[string]string{
		"Content-Type": "x-protobuf",
	}
}

func (p *WeiboRta) constructBidCampaigns(accountIDs []int64, tokenItem *plutusContext.TokenItem) map[int64]map[int64]*plutusContext.BidStrategy {
	bidCampaigns := make(map[int64]map[int64]*plutusContext.BidStrategy, len(accountIDs))
	for _, accountID := range accountIDs {
		if campaigns, ok := tokenItem.UserCampaigns[accountID]; ok {
			bidCampaigns[accountID] = campaigns
		}
	}
	return bidCampaigns
}

func (p *WeiboRta) md5Lower(value string) string {
	if value == "" {
		return ""
	}
	return strings.ToLower(crypto.MD5([]byte(value)))
}
