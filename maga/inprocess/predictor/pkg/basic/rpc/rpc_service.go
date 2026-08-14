package rpc

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/port/grpc"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"
)

type RpcService struct{}

func NewRpcService() *RpcService {
	return &RpcService{}
}

func (r *RpcService) NewAIEmbService() (content_grpc.UnifiedEmbeddingServiceClient, error) {
	conn, err := grpc.DialContext(context.Background(), "unified-embedding")
	if err != nil {
		return nil, err
	}
	return content_grpc.NewUnifiedEmbeddingServiceClient(conn), nil
}
