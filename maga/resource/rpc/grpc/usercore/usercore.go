package usercore

import (
	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	ucrpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/usercore"
)

type UserCore struct {
}

func (r UserCore) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := ucrpc.NewRPCClient(user_core.NewUserServiceClient(grpcClient))
	return serviceClient, nil
}
