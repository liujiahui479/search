package tritoninference

import (
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc/gpuklara"
	"git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference/inference"

	tirpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/tritoninference"
)

type TritonInferenceClient struct{}

func (t *TritonInferenceClient) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := gpuklara.NewGRPCKlaraClient(name, config)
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

	client := inference.NewGRPCInferenceServiceClient(grpcClient)
	return tirpc.NewRPCClient(client, timeout), nil
}
