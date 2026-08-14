package userprivacysettings

import (
	"git.in.zhihu.com/one-rpc-go/thrift-user_core/user_core_thrift/user_privacy_settings"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type UserPrivacySettings struct{}

func (u *UserPrivacySettings) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return user_privacy_settings.NewUserPrivacySettingsServiceClient(thriftClient), nil
}
