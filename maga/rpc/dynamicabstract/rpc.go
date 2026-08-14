package dynamicabstract

import (
	"context"
	"time"

	"git.in.zhihu.com/pb-go/zsearch-proto/relevance"
)

type RPCClient struct {
	client  relevance.DynamicAbstractServiceClient
	timeout time.Duration
}

func NewRPCClient(client relevance.DynamicAbstractServiceClient, timeout time.Duration) *RPCClient {
	return &RPCClient{
		client:  client,
		timeout: timeout,
	}
}

func (c *RPCClient) BatchGetDynamicAbstract(ctx context.Context, req *relevance.BatchGetDynamicAbstractRequest) (*relevance.BatchGetDynamicAbstractResponse, error) {
	if req == nil {
		return &relevance.BatchGetDynamicAbstractResponse{}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.BatchGetDynamicAbstract(ctx, req)
}
