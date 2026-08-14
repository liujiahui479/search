package zplus

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
)

type ZPlus struct{}

func (t *ZPlus) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClientConn, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	client := promotion_deliver.NewPromotionDeliverServiceClient(grpcClientConn)

	return client, nil
}
