package embedding

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"

	"git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"
)

type Embedding struct{}

func (r *Embedding) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := content_grpc.NewUnifiedEmbeddingServiceClient(grpcClient)
	return serviceClient, nil
}
