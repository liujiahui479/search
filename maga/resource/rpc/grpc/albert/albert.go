package albert

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
)

type Albert struct{}

func (a *Albert) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := albert.NewDreamAlbertClient(grpcClient)
	return serviceClient, nil
}
