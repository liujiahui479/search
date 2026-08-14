package zpredicter

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"

	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

type Zpredicter struct{}

func (t Zpredicter) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClientConn, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	client := serving.NewPredictServiceClient(grpcClientConn)

	return client, nil
}
