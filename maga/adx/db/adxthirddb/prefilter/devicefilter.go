package filter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

func (t *ThirdPreRequestFilter) DeviceFilter(_ context.Context, requestContext *model.FrameRequestContext, user *model.FrameUser, _ *adxdsp.AdxDsp, _ *adxorder.AdxOrder) (filtered bool, reason string) {
	bizUser := user.GetBizUser()
	if bizUser.DeviceInfo == nil {
		return true, DeviceFilterBlank
	}
	switch requestContext.GetBizContext().PlatformType {
	case modelContext.PlatformTypeAndroid, modelContext.PlatformHarmonyApp:
		if requestContext.GetBizContext().ZoneID == modelZone.AdZoneMobileQABottom {
			if bizUser.DeviceInfo.OAID == "" && bizUser.DeviceInfo.OAIDMd5 == "" {
				return true, DeviceFilterBlankAndroid
			}
		}
		if bizUser.DeviceInfo.IMEI == "" && bizUser.DeviceInfo.OAID == "" && bizUser.DeviceInfo.AndroidID == "" {
			return true, DeviceFilterBlankAndroid
		}
	case modelContext.PlatformTypeIOS:
		if requestContext.GetBizContext().ZoneID == modelZone.AdZoneMobileQABottom {
			if bizUser.DeviceInfo.IDFA == "" && bizUser.DeviceInfo.IDFAMd5 == "" {
				return true, DeviceFilterBlankIOS
			}
		}
		if bizUser.DeviceInfo.IDFA == "" && len(bizUser.DeviceInfo.CAIDs) == 0 {
			return true, DeviceFilterBlankIOS
		}
	default:
		return true, DeviceFilterBlankPlatform
	}
	return
}
