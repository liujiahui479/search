package zfeature

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"

	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

type Zfeature struct{}

func (t Zfeature) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClientConn, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	client := serving.NewFeatureServiceClient(grpcClientConn)

	return client, nil
}
