package service

import (
	"context"
	"fmt"
	"net/http"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/go/cafe/rest"
	"google.golang.org/grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/service"
)

type HTTPServiceDemo struct {
	scheduler service.GraphScheduler
}

func (s *HTTPServiceDemo) HTTPProcessor(router *rest.Mux, scheduler service.GraphScheduler) {
	s.scheduler = scheduler
	router.Get("/hello", s.run)
}

func (s *HTTPServiceDemo) RegisterService(grpc grpc.ServiceRegistrar, scheduler service.GraphScheduler) {
}

func (s *HTTPServiceDemo) run(response http.ResponseWriter, request *http.Request) {
	fmt.Println("hello world")
	zagContext := buildZagFrameworkContext(context.Background())
	_, err := s.scheduler.Run(context.Background(), "demo", zagContext)
	if err != nil {
		fmt.Println("error: ", err.Error())
	}
	response.Write([]byte("hello world"))
}

func buildZagFrameworkContext(ctx context.Context) *model.FrameworkContext {

	requestContext := model.NewFrameRequestContext()
	requestContext.SetBizContext(&modelContext.Context{})
	commonRequestContext := requestContext.GetCommonContext()
	commonRequestContext.SetServiceName("demo")
	commonRequestContext.SetSysContext(ctx)
	commonRequestContext.SetLimit(10)

	return model.NewFrameworkContext(requestContext)
}
