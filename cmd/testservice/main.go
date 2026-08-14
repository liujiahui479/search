package main

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/cmd/testservice/taskcontroller"
	"net"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/grpc"
	"git.in.zhihu.com/go/cafe"
	"git.in.zhihu.com/go/cafe/rest"
	"git.in.zhihu.com/go/cafe/rest/defaults"
	"git.in.zhihu.com/go/cafe/rpc"
	api "git.in.zhihu.com/one-rpc-go/grpc-task-test-service/testservice/proto"
	grpc2 "google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

func main() {

	grpcBundle := rpc.NewGRPCBundle(
		"test-server",
		rpc.GRPCListen(net.JoinHostPort("", strconv.FormatInt(9999, 10))),
		rpc.GRPCServerFactory(func() *grpc.Server {
			return grpc.NewServer(
				grpc2.ChainUnaryInterceptor(setHTTPHeader),
				grpc2.KeepaliveParams(keepalive.ServerParameters{
					MaxConnectionIdle:     10 * time.Minute,
					MaxConnectionAge:      10 * time.Minute,
					MaxConnectionAgeGrace: 5 * time.Minute,
					Time:                  5 * time.Second,
					Timeout:               5 * time.Second,
				}),
				grpc2.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
					MinTime:             30 * time.Second,
					PermitWithoutStream: true,
				}),
				grpc2.MaxRecvMsgSize(30*1024*1024),
				grpc2.MaxSendMsgSize(30*1024*1024),
			)
		}),
	)
	api.RegisterTaskControllerServer(grpcBundle.Server, taskcontroller.NewTestControllerServer())

	app := cafe.NewApplication(
		cafe.SentryIncludePaths("commercial/zplus-engine/deliver"),
		cafe.WithProfiler(int(6060)))

	httpRouter := defaults.Router()
	httpRouter.Get("/", nil)
	httpBundle := rest.New(
		rest.WithRouter(httpRouter),
		rest.Port(int(4040)),
	)
	app.AddBundle(grpcBundle, httpBundle)
	app.Run()
}

func setHTTPHeader(ctx context.Context, req any, info *grpc2.UnaryServerInfo, handler grpc2.UnaryHandler) (resp any, err error) {
	const flowTagHeader = "baggage-flow-tag"
	meta, _ := metadata.FromIncomingContext(ctx)
	tag := meta.Get(flowTagHeader)

	if len(tag) > 0 {
		ctx = context.WithValue(ctx, flowTagHeader, tag[0])
	}
	return handler(ctx, req)
}
