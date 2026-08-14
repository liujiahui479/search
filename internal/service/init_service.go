package service

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/maga/service"
	"net"
	"strconv"

	lablog "git.in.zhihu.com/data/zlab-go/client/log"
	"git.in.zhihu.com/go/base/grpc"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/tzone"
	"git.in.zhihu.com/go/cafe"
	"git.in.zhihu.com/go/cafe/log_mate"
	"git.in.zhihu.com/go/cafe/rest"
	"git.in.zhihu.com/go/cafe/rest/defaults"
	"git.in.zhihu.com/go/cafe/rest/middleware"
	"git.in.zhihu.com/go/cafe/rpc"
	"github.com/go-redis/redis/v8"
	"github.com/sirupsen/logrus"
	grpc2 "google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func InitService(config *Option, serviceMeta Meta, graphScheduler service.GraphScheduler) (*cafe.BaseApplication, error) {
	serviceOption := config.Service

	setLogLevel(config)

	var app *cafe.BaseApplication
	switch serv := serviceMeta.(type) {
	case ThriftService:
		app = initThriftService(serv.ThriftProcessor(graphScheduler), serviceOption)
	case HTTPService:
		app = initHTTPService(serv, graphScheduler, serviceOption)

	default:
		app = initGrpcService(serv, graphScheduler, serviceOption)
	}

	return app, nil
}

func initThriftService(processer tzone.TProcessor, opt Service) *cafe.BaseApplication {
	app := cafe.NewApplication(
		cafe.SentryIncludePaths(opt.SentryPath),
		cafe.WithProfiler(int(opt.Port.Pprof)))
	app.AddBundle(rpc.NewTZoneBundle(
		opt.Target,
		rpc.TZoneListen(net.JoinHostPort("", strconv.FormatInt(opt.Port.Thrift, 10))),
		rpc.WithTZoneServiceMap(map[string]tzone.TProcessor{
			opt.Name: processer,
		}),
	))

	httpRouter := defaults.Router()
	httpRouter.Get("/", nil)
	httpBundle := rest.New(
		rest.WithRouter(httpRouter),
		rest.Port(int(opt.Port.HTTP)),
	)
	fmt.Println("http 健康检查 port:", opt.Port.HTTP)
	app.AddBundle(httpBundle)
	return app
}

func initGrpcService(service Meta, scheduler service.GraphScheduler, opt Service) *cafe.BaseApplication {

	grpcBundle := rpc.NewGRPCBundle(
		opt.Target,
		rpc.GRPCListen(net.JoinHostPort("", strconv.FormatInt(opt.Port.Grpc, 10))),
		rpc.GRPCServerFactory(func() *grpc.Server {
			return grpc.NewServer(grpc2.ChainUnaryInterceptor(setHTTPHeader))
		}),
	)
	service.RegisterService(grpcBundle.Server, scheduler)

	app := cafe.NewApplication(
		cafe.SentryIncludePaths(opt.SentryPath),
		cafe.WithProfiler(int(opt.Port.Pprof)))

	httpRouter := defaults.Router()
	httpRouter.Get("/", nil)
	httpBundle := rest.New(
		rest.WithRouter(httpRouter),
		rest.Port(int(opt.Port.HTTP)),
	)
	app.AddBundle(httpBundle, grpcBundle)
	return app
}

func initHTTPService(service HTTPService, scheduler service.GraphScheduler, opt Service) *cafe.BaseApplication {

	r := rest.NewRouter()
	r.Use(middleware.Base)
	r.Use(middleware.RealIP)
	r.Use(middleware.ZhihuCORS([]string{"*"}))
	r.Use(middleware.CheckHealth)
	r.Use(middleware.RenderOnce)
	r.Use(middleware.PanicAsError)
	r.Use(middleware.CheckHealth)

	service.HTTPProcessor(r, scheduler)

	httpBundle := rest.New(
		rest.WithRouter(r),
		rest.Port(int(opt.Port.HTTP)),
	)

	app := cafe.NewApplication(
		cafe.Name(opt.Target),
		cafe.SentryIncludePaths(opt.SentryPath),
		cafe.WithProfiler(int(opt.Port.Pprof)))

	app.AddBundle(httpBundle)
	app.Run()

	return app
}

func setLogLevel(option *Option) {
	lablog.SetLevel(logrus.Level(option.LogLevel))

	for _, logger := range log.GetLoggers() {
		logger.SetLevel(log.Level(option.LogLevel))
	}

	log_mate.SyncCfg()

	redis.SetLogger(LogDiscord{})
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

type LogDiscord struct {
}

func (receiver LogDiscord) Printf(ctx context.Context, format string, v ...interface{}) {
}
