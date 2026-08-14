package service

import (
	"context"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/tzone"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame/consts"
	"google.golang.org/grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/service"
)

type PlutusService struct {
	scheduler service.GraphScheduler
}

func (s *PlutusService) ThriftProcessor(scheduler service.GraphScheduler) tzone.TProcessor {
	s.scheduler = scheduler
	return assigner_engine_thrift.NewAssignerContentServiceProcessor(s)
}

func (s *PlutusService) RegisterService(grpc grpc.ServiceRegistrar, scheduler service.GraphScheduler) {
}

func (s *PlutusService) GetAds(ctx context.Context, request *assigner_engine_thrift.Request) (r *assigner_engine_thrift.Response, err error) {
	frameworkContext := s.buildZagFrameworkContext(ctx, request)

	scene := GetZagScene(ctx, frameworkContext.RequestContext)
	response, err := s.scheduler.Run(ctx, scene, frameworkContext)
	if err != nil {
		return nil, err
	}
	r, _ = response.RequestContext.GetBizContext().Response.(*assigner_engine_thrift.Response)
	return r, err
}

func (s *PlutusService) buildZagFrameworkContext(ctx context.Context, request *assigner_engine_thrift.Request) *model.FrameworkContext {

	requestContext := model.NewFrameRequestContext()

	commonRequestContext := requestContext.GetCommonContext()
	commonRequestContext.SetServiceName("adserver")
	commonRequestContext.SetRequestId(request.GetPvID())
	commonRequestContext.SetSysContext(ctx)
	commonRequestContext.SetLimit(10)

	header := convertLower(request.Info)

	bizContext := s.constructBizContext(ctx, request, header)
	requestContext.SetBizContext(bizContext)

	user, ok := commonRequestContext.GetLogicData(consts.User_key).(*model.FrameUser)
	if !ok {
		log.Fatal(ctx, "zagModel类型转换失败.")
	}
	s.constructUser(ctx, request, header, user)
	return model.NewFrameworkContext(requestContext)
}

func convertLower(reqInfo map[string]string) (lowerReqInfo map[string]string) {
	lowerReqInfo = make(map[string]string, len(reqInfo))
	for k, v := range reqInfo {
		lowerReqInfo[strings.ToLower(k)] = v
	}
	return lowerReqInfo
}

const (
	ZagScenePreview    string = "preview"
	ZagScenePrefetch   string = "prefetch"
	ZagSceneSearchMate string = "searchmate"
	ZagSceneDefault    string = "base"
)

func GetZagScene(ctx context.Context, requestCtx *model.FrameRequestContext) string {

	if requestCtx.GetBizContext().Prefetch {
		return ZagScenePrefetch
	}

	if requestCtx.GetBizContext().Preview != nil {
		return ZagScenePreview
	}

	if requestCtx.GetBizContext().ZoneID == zone.AdZoneSearchMate {
		return ZagSceneSearchMate
	}
	return ZagSceneDefault
}
