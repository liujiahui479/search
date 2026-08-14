package predictor

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"

	"git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
)

type Predictor struct{}

func (t *Predictor) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	return predictor.NewPredictorClient(grpcClient), nil
}
