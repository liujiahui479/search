package usercore

import (
	"git.in.zhihu.com/one-rpc-go/thrift-user_core/user_core_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type UserCore struct {
}

func (u *UserCore) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return user_core_thrift.NewUserServiceClient(thriftClient), nil
}
