package appab

import (
	"git.in.zhihu.com/data/zlab-proto/zlabpb"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
)

type APPAB struct {
}

func (a *APPAB) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := zlabpb.NewABServiceClient(grpcClient)
	return serviceClient, nil
}
