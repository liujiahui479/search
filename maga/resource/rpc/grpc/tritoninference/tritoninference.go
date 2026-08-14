package tritoninference

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc/gpuklara"
	"git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference/inference"
)

type TritonInference struct{}

func (t *TritonInference) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := gpuklara.NewGRPCKlaraClient(name, config)
	if err != nil {
		return nil, err
	}
	return inference.NewGRPCInferenceServiceClient(grpcClient), nil
}
