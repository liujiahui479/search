package userprivacysettings

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-user_core/user_core_thrift/user_privacy_settings"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	androidCustomAppVersion = "7.33.0"
	iosCustomAppVersion     = "7.33.1"
)

// @TYPE: user
type UserPrivacySettings struct {
	*user.Logger

	UserPrivacySettingsService user_privacy_settings.UserPrivacySettingsService `inject:"rpc_service"`
}

func (z *UserPrivacySettings) InitLogic(name string, config map[string]string) (any, error) {
	z.Logger = user.NewLogger(name, config)
	z.LogFunc = z.PrivacySettings
	return z, nil
}

func (z *UserPrivacySettings) PrivacySettings(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	var settings *modelUser.UserPrivacySettings
	modelCtx := requestCtx.GetBizContext()
	isApp := z.isApp(modelCtx.ClientVersion)

	if !isApp {
		settings = &modelUser.UserPrivacySettings{
			PrivacyModel:               typeconv.ToPointer(modelUser.PrivacyModelFull),
			IsRecommendationAuthorized: typeconv.ToPointer(true),
		}
	}

	if user.MemberId() != 0 && !adxModel.IsDreamZone(requestCtx.GetBizContext().ZoneID) {
		settings = z.getUserPrivacySettings(ctx, user.MemberId())
	}

	if (modelCtx.PlatformType == modelContext.PlatformTypeAndroid && !version.Compare(modelCtx.ClientVersion, androidCustomAppVersion)) ||
		(modelCtx.PlatformType == modelContext.PlatformTypeIOS && !version.Compare(modelCtx.ClientVersion, iosCustomAppVersion)) {
		if settings == nil {
			settings = &modelUser.UserPrivacySettings{}
		}
		settings.IsRecommendationAuthorized = typeconv.ToPointer(true)
		user.GetBizUser().PrivacySettings = settings
		return nil
	}

	if isApp && user.MemberId() == 0 {
		if settings == nil {
			settings = &modelUser.UserPrivacySettings{}
		}
		settings.PrivacyModel = typeconv.ToPointer(modelUser.PrivacyModelUnset)
	}
	user.GetBizUser().PrivacySettings = settings
	return nil
}

func (z *UserPrivacySettings) isApp(version string) bool {
	return version != ""
}

func (z *UserPrivacySettings) getUserPrivacySettings(ctx context.Context, memberID int64) *modelUser.UserPrivacySettings {
	param := user_privacy_settings.NewGetUserPrivacySettingParam()
	param.MemberID = memberID
	resp, err := z.UserPrivacySettingsService.GetUserPrivacySettings(ctx, param)
	if err != nil || resp == nil {
		return nil
	}
	return &modelUser.UserPrivacySettings{
		PrivacyModel:               z.parsePrivacyModel(resp.PrivacyModel),
		IsRecommendationAuthorized: typeconv.ToPointer(resp.IsRecommendationAuthorized),
	}
}

func (z *UserPrivacySettings) parsePrivacyModel(privacyModel user_privacy_settings.PrivacyModel) *modelUser.PrivacyModel {
	switch privacyModel {
	case user_privacy_settings.PrivacyModel_BROWSE_MODEL:
		return typeconv.ToPointer(modelUser.PrivacyModelBrowse)
	case user_privacy_settings.PrivacyModel_BASIC_MODEL:
		return typeconv.ToPointer(modelUser.PrivacyModelBasic)
	case user_privacy_settings.PrivacyModel_FULL_MODEL:
		return typeconv.ToPointer(modelUser.PrivacyModelFull)
	default:
		return typeconv.ToPointer(modelUser.PrivacyModelUnset)
	}
}
