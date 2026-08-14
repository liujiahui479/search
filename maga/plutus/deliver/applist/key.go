package applist

import (
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

const dataDays = 5

func redisKey(requestCtx *model.FrameRequestContext, user *model.FrameUser, oneID int64) string {
	platform := getPlatform(user.GetBizUser().DeviceInfo.DeviceType, requestCtx.GetBizContext().PlatformType)
	if platform == "" {
		return ""
	}
	return fmt.Sprintf("last-applist:%s:%d", platform, oneID)
}

func getPlatform(deviceType string, platformType int64) string {
	switch deviceType {
	case "AndroidPhone", "Phone":
		switch platformType {
		case modelContext.PlatformTypeIOS:
			return "ios"
		case modelContext.PlatformTypeAndroid:
			return "android"
		}
	case "Pad":
		if platformType == modelContext.PlatformTypeIOS {
			return "ipad"
		}
	}

	switch platformType {
	case modelContext.PlatformTypeIOS:
		return "ios"
	case modelContext.PlatformTypeAndroid:
		return "android"
	default:
		return ""
	}
}

func validRequest(requestCtx *model.FrameRequestContext, user *model.FrameUser) bool {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneNuwa:
	default:
		return false
	}
	return plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID != 0
}
