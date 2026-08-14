package gpuklara

import (
	"context"
	"fmt"
	"strings"
	"time"

	magagrpc "git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	basegrpc "git.in.zhihu.com/go/base/grpc"
	tgrpc "git.in.zhihu.com/go/base/telemetry/integrations/grpc"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference/inference"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/metadata"
)

type GpuKlara struct{}

func (t *GpuKlara) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := NewGRPCKlaraClient(name, config)
	if err != nil {
		return nil, err
	}
	return inference.NewGRPCInferenceServiceClient(grpcClient), nil
}

func NewGRPCKlaraClient(name string, config map[string]string) (*grpc.ClientConn, error) {

	target, ok := config["target"]
	if !ok {
		return nil, fmt.Errorf("%v target is required", name)
	}

	var opts []grpc.DialOption
	if timeOut, ok := config["timeout"]; ok {
		to, err := time.ParseDuration(timeOut)
		if err != nil {
			return nil, err
		}
		opts = append(opts, grpc.WithChainUnaryInterceptor(magagrpc.UnaryClientInterceptor(to)))
	}

	if ip, ok := config["address"]; ok {
		split := strings.Split(ip, ":")
		if len(split) != 2 {
			return nil, fmt.Errorf("rpc:%v ip format error,it must be host:port", name)
		}
		target = ip
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	opts = append(getDefaultOpts(), opts...)
	return grpc.DialContext(ctx, target, opts...)
}

func getDefaultOpts() (opts []basegrpc.DialOption) {
	defaultOpts := []grpc.DialOption{grpc.WithConnectParams(grpc.ConnectParams{
		Backoff:           backoff.DefaultConfig,
		MinConnectTimeout: 500 * time.Millisecond,
	})}
	opts = append(defaultOpts, opts...)

	overwriteOpts := []grpc.DialOption{
		grpc.WithChainUnaryInterceptor(withClientTelemetry),
		grpc.WithInsecure(),
		grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
	}
	opts = append(opts, overwriteOpts...)

	return opts
}

func withClientTelemetry(ctx context.Context, method string, req, reply interface{}, cc *basegrpc.ClientConn, invoker basegrpc.UnaryInvoker, opts ...basegrpc.CallOption) error {
	service := cc.Target()
	service = strings.TrimPrefix(service, "/")
	service = "GRPC_" + service
	ctx = metadata.AppendToOutgoingContext(ctx, "x-zone-origin", zae.Service(),
		"x-zone-origin-app", zae.App(),
		"x-zone-origin-unit", zae.Service(),
		"x-zone-origin-token", zae.AppToken(),
		"x-zone-origin-region", zae.Region())

	return tgrpc.WithClientTelemetry(ctx, service, method, req, reply, cc, invoker, opts...)
}
