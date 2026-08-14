package service

import (
	"git.in.zhihu.com/ad-engine/tower/maga/service"
	"git.in.zhihu.com/go/base/tzone"
	router "git.in.zhihu.com/go/cafe/rest"
	"google.golang.org/grpc"
)

type Meta interface {
	RegisterService(s grpc.ServiceRegistrar, scheduler service.GraphScheduler)
}

type ThriftService interface {
	Meta
	ThriftProcessor(scheduler service.GraphScheduler) tzone.TProcessor
}

type HTTPService interface {
	Meta
	HTTPProcessor(router *router.Mux, scheduler service.GraphScheduler)
}
