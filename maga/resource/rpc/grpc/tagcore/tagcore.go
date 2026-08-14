package tagcore

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

type TagCore struct{}

func (t TagCore) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	client := tag_core.NewTagServiceClient(grpcClient)
	return client, nil
}
