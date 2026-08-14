package dynamicabstract

import (
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	darpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/dynamicabstract"
	"git.in.zhihu.com/pb-go/zsearch-proto/relevance"
)

type DynamicAbstractClient struct{}

func (d *DynamicAbstractClient) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}

	timeoutRow, ok := config["timeout"]
	if !ok {
		return nil, fmt.Errorf("%s timeout is required", name)
	}
	timeout, err := time.ParseDuration(timeoutRow)
	if err != nil {
		return nil, err
	}

	client := relevance.NewDynamicAbstractServiceClient(grpcClient)
	return darpc.NewRPCClient(client, timeout), nil
}
