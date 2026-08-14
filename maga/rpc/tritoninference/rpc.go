package tritoninference

import (
	"context"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference/inference"
)

type RPCClient struct {
	client  inference.GRPCInferenceServiceClient
	timeout time.Duration
}

func NewRPCClient(client inference.GRPCInferenceServiceClient, timeout time.Duration) *RPCClient {
	return &RPCClient{
		client:  client,
		timeout: timeout,
	}
}

func (c *RPCClient) ModelInfer(ctx context.Context, req *inference.ModelInferRequest) (*inference.ModelInferResponse, error) {
	if req == nil {
		return &inference.ModelInferResponse{}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.ModelInfer(ctx, req)
}
