package dmpprod

import (
	"fmt"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-dmp_prod/dmp_prod"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	dprpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/dmpprod"
)

type DmpProd struct {
}

func (r *DmpProd) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}

	var timeout time.Duration
	timeoutRow, ok := config["timeout"]
	if !ok {
		return nil, fmt.Errorf("timeout is required")
	}
	timeout, err = time.ParseDuration(timeoutRow)
	if err != nil {
		return nil, err
	}

	serviceClient := dprpc.NewRPCClient(dmp_prod.NewDmpProdServiceClient(grpcClient), timeout)
	return serviceClient, nil
}
