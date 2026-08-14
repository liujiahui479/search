package dynamicabstract

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	"git.in.zhihu.com/pb-go/zsearch-proto/relevance"
)

type DynamicAbstract struct{}

func (d DynamicAbstract) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	return relevance.NewDynamicAbstractServiceClient(grpcClient), nil
}
