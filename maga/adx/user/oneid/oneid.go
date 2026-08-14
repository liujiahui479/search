package oneid

import (
	"context"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-user_prod/user_prod_thrift/one_user_id"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

// @TYPE: user
type OneID struct {
	OneUserID one_user_id.OneUserIDService `inject:"one_user_id"`
}

func (o *OneID) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, frameUser *model.FrameUser) error {
	bizUser := frameUser.GetBizUser()
	if bizUser.OneID != 0 || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneNuwa {
		return nil
	}
	deviceInfo := bizUser.DeviceInfo
	if deviceInfo == nil {
		return nil
	}

	param := buildParam(deviceInfo, requestCtx.GetBizContext().PlatformType)
	if !hasDeviceIdentifier(param) {
		return nil
	}
	statsd.Increment("ad-assigner-tower.request_one_id.getDeviceOneIDAll.count")
	resp, err := o.OneUserID.GetOrCreateDeviceOneID(ctx, param)
	if err != nil {
		statsd.Increment("ad-assigner-tower.request_one_id.getDeviceOneIDError.count")
		return nil
	}
	if resp == nil || resp.GetDeviceOneID() == 0 {
		statsd.Increment("ad-assigner-tower.request_one_id.getDeviceOneIDZero.count")
		return nil
	}
	bizUser.OneID = resp.GetDeviceOneID()
	return nil
}

func hasDeviceIdentifier(param *one_user_id.GetOneUserIDParam) bool {
	return param != nil && (param.IsSetImei() || param.IsSetImeiMd5() ||
		param.IsSetIdfa() || param.IsSetIdfaMd5() || param.IsSetOaid() ||
		param.IsSetAndroidID() || param.IsSetAndroidIDMd5() ||
		param.IsSetCaid() || param.IsSetCaidSource())
}

func buildParam(deviceInfo *modelUser.DeviceInfo, platformType int64) *one_user_id.GetOneUserIDParam {
	param := one_user_id.NewGetOneUserIDParam()
	param.Imei = emptyNil(deviceInfo.IMEI)
	param.ImeiMd5 = emptyNil(deviceInfo.IMEIMd5)
	param.Idfa = emptyNil(deviceInfo.IDFA)
	param.IdfaMd5 = emptyNil(deviceInfo.IDFAMd5)
	param.Oaid = emptyNil(deviceInfo.OAID)
	param.AndroidID = emptyNil(deviceInfo.AndroidID)
	param.AndroidIDMd5 = emptyNil(deviceInfo.AndroidIDMd5)
	if len(deviceInfo.CAIDs) > 0 && deviceInfo.CAIDs[0] != nil {
		param.Caid = emptyNil(deviceInfo.CAIDs[0].Caid)
	}
	if platformType == modelContext.PlatformTypeIOS && param.Caid == nil {
		param.CaidSource = emptyNil(generateCaidSource(deviceInfo))
	}
	return param
}

func generateCaidSource(deviceInfo *modelUser.DeviceInfo) string {
	var builder strings.Builder
	for _, value := range []string{
		deviceInfo.BootTime,
		deviceInfo.DeviceNameMd5,
		deviceInfo.Memory,
		deviceInfo.Disk,
		deviceInfo.SysFileTime,
		deviceInfo.HardwareModel,
		deviceInfo.CountryCode,
		deviceInfo.Language,
		deviceInfo.TimeZone,
	} {
		builder.WriteString(value)
	}
	if builder.Len() == 0 {
		return ""
	}
	builder.WriteString(deviceInfo.Model)
	return crypto.MD5([]byte(builder.String()))
}

func emptyNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
