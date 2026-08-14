package installtedapplist

import (
	"context"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/db/userinstalledapplist"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

// @TYPE: user
type UserInstalledAPPList struct {
	*user.Logger

	UserInstalledAPPListKV db.KV[userinstalledapplist.Key, []string] `inject:"user_installed_app_list_kv"`
	PlatfromWhiteList      []string                                  `config:"platfrom_white_list"`
}

func (u *UserInstalledAPPList) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = user.NewLogger(name, config)
	u.LogFunc = u.Get
	return u, nil
}

func (u *UserInstalledAPPList) Get(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}
	platform := u.platform(user.GetBizUser().DeviceInfo.DeviceType, requestCtx.GetBizContext().PlatformType)
	if platform == "" {
		return nil
	}
	if len(u.PlatfromWhiteList) > 0 && !slices.Contains(u.PlatfromWhiteList, platform) {
		return nil
	}
	installed := user.GetBizUser().InstalledAPPList

	if !u.shouldMergeInstalledAPPList(requestCtx.GetBizContext().ZoneID) && len(installed) > 0 {
		return nil
	}
	key := userinstalledapplist.Key{
		UserID:   user.MemberId(),
		Platform: platform,
	}

	result, err := u.UserInstalledAPPListKV.Get(ctx, key)
	if err != nil {
		log.Errorf(ctx, "GetUserAppList param:%d|%s error: %v", key.UserID, key.Platform, err)
	}
	user.GetBizUser().InstalledAPPList = u.mergeInstalledAPPList(installed, result)
	return nil
}

func (u *UserInstalledAPPList) mergeInstalledAPPList(installed, result []string) []string {
	if len(installed) == 0 {
		return result
	}
	if len(result) == 0 {
		return installed
	}
	for _, app := range result {
		if app == "" || slices.Contains(installed, app) {
			continue
		}
		installed = append(installed, app)
	}
	return installed
}

func (u *UserInstalledAPPList) shouldMergeInstalledAPPList(zoneID int64) bool {
	switch zoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneNuwa:
		return true
	}
	return false
}

func (u *UserInstalledAPPList) platform(deviceType string, platformType int64) string {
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
