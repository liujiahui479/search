package adx

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/tzone"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/ad_slot_check"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/caid"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/sdkinfo"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/ssp"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame/consts"
	"google.golang.org/grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/service"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/bizcontext"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/parse"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aescfb"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/turbo/gaodesdk"
)

type AdAssignerService struct {
	scheduler service.GraphScheduler

	cityCodeHelper *gaodesdk.CityCodeHelper

	aesCFB *aescfb.AesCFB
}

func (a *AdAssignerService) ThriftProcessor(scheduler service.GraphScheduler) tzone.TProcessor {
	a.scheduler = scheduler
	a.cityCodeHelper = gaodesdk.InitCityCodeHelper()
	a.aesCFB = aescfb.NewAesCFB("Js1uOolASt6OmD08yLKLc")
	return assigner_thrift.NewAssignerServiceProcessor(a)
}

func (a *AdAssignerService) RegisterService(_ grpc.ServiceRegistrar, _ service.GraphScheduler) {
}

func (a *AdAssignerService) GetAds(ctx context.Context, req *assigner_thrift.Request) (res *assigner_thrift.Response, err error) {
	startTime := time.Now()
	defer func() {
		statsd.Timing(fmt.Sprintf("ad-assigner-tower.service.timing.%d", req.GetAdZoneID()), time.Since(startTime))
		statsd.Increment(fmt.Sprintf("ad-assigner-tower.service.reqeust.zone.%d", req.GetAdZoneID()))
	}()

	frameworkCtx := NewFrameworkContext(ctx, req, a.cityCodeHelper, a.aesCFB)
	officeFlag := strings.ToLower(req.Info["X-Traffic-Source"]) == "office"
	if officeFlag || bizcontext.Preview(req.GetAdPreview(), int64(req.GetAdZoneID())) != nil {
		log.Warnf(ctx, "[DebugInfo] loginID:%v, request:%s", req.GetUserID(), json.StructureToJSONString(req))
	}

	adxResponse, err := a.scheduler.Run(ctx, "adx", frameworkCtx)
	if err != nil {
		log.Errorf(ctx, "getAds adx response is nil %s", err)
		return res, err
	}
	res, _ = adxResponse.RequestContext.GetBizContext().Response.(*assigner_thrift.Response)
	if officeFlag || bizcontext.Preview(req.GetAdPreview(), int64(req.GetAdZoneID())) != nil {
		log.Warnf(ctx, "[DebugInfo] loginID:%v, response:%s", req.GetUserID(), json.StructureToJSONString(res))
	}
	return res, nil
}

func (a *AdAssignerService) GetSSPAds(_ context.Context, _ *ssp.SSPRequest) (r *ssp.SSPResponse, err error) {
	panic("implement me")
}

func (a *AdAssignerService) SDKPrefetchInfo(_ context.Context, _ *assigner_thrift.Request) (*sdkinfo.SDKResponse, error) {
	panic("implement me")
}

func (a *AdAssignerService) SetCampaignSequence(_ context.Context, _ *assigner_thrift.SetCampaignSequenceParam) (err error) {
	panic("implement me")
}

func (a *AdAssignerService) GetCAID(ctx context.Context, request *caid.CAIDRequest) (r *caid.CAIDResponse, err error) {
	if request.GetXSuger() == "" && request.GetClientID() == "" {
		statsd.Increment("ad-assigner.request_caid.device_empty")
		return &caid.CAIDResponse{}, fmt.Errorf("empty suger %s", request.GetClientID())
	}
	statsd.Increment("ad-assigner.request_caid.total")

	errLogMsg := fmt.Sprintf("caid suger:%s ", request.GetXSuger())
	sugarHeaders, sugarDevice := parse.Suger(ctx, request.GetXSuger(), errLogMsg, request.GetClientID())
	sugarDevice.OsVersion = sugarHeaders["OSV"]

	frameworkContext := model.NewFrameRequestContext()
	commonRequestContext := frameworkContext.GetCommonContext()
	commonRequestContext.SetServiceName("ad-assigner-caid")
	commonRequestContext.SetSysContext(ctx)

	frameworkContext.SetBizContext(&modelContext.Context{
		ZoneID:        2083,
		Headers:       sugarHeaders,
		ClientVersion: sugarHeaders["OSV"],
		PlatformType:  modelContext.PlatformTypeIOS,
	})
	frameworkUser, ok := commonRequestContext.GetLogicData(consts.User_key).(*model.FrameUser)
	if !ok {
		log.Fatal(context.Background(), "zagModel类型转换失败.")
	}
	frameworkUser.SetMemberId(0)
	frameworkUser.SetBizUser(
		&modelUser.User{
			DeviceInfo: sugarDevice,
		})
	if sugarDevice.UDID != "" {
		frameworkUser.SetClientId(sugarDevice.UDID)
	} else {
		frameworkUser.SetClientId(request.GetClientID())
	}
	adxResponse, err := a.scheduler.Run(ctx, "caid", model.NewFrameworkContext(frameworkContext))
	if err != nil {
		log.Errorf(ctx, "getAds adx response is nil %s", err)
		return &caid.CAIDResponse{}, err
	}
	res, _ := adxResponse.RequestContext.GetBizContext().Response.(*caid.CAIDResponse)
	if res != nil && len(res.Caids) > 0 {
		statsd.Increment("ad-assigner.request_caid.success")
	}

	return res, nil
}

func (a *AdAssignerService) CheckAdSlot(ctx context.Context, request *ad_slot_check.CheckAdSlotRequest) (*ad_slot_check.CheckAdSlotResponse, error) {
	if request == nil {
		return &ad_slot_check.CheckAdSlotResponse{IsFilled: true}, nil
	}
	statsd.Increment("ad-assigner.request_ad_slot_check.total")

	frameworkContext := NewAdSlotCheckFrameworkContext(ctx, request)
	adxResponse, err := a.scheduler.Run(ctx, "ad_slot_check", frameworkContext)
	if err != nil {
		log.Errorf(ctx, "check ad slot response is nil %s", err)
		statsd.Increment("ad-assigner.request_ad_slot_check.fail_open")
		return &ad_slot_check.CheckAdSlotResponse{IsFilled: true}, nil
	}
	res, _ := adxResponse.RequestContext.GetBizContext().Response.(*ad_slot_check.CheckAdSlotResponse)
	if res == nil {
		res = &ad_slot_check.CheckAdSlotResponse{IsFilled: true}
	}
	if res.GetIsFilled() {
		statsd.Increment("ad-assigner.request_ad_slot_check.filled")
	} else {
		statsd.Increment("ad-assigner.request_ad_slot_check.unfilled")
	}
	return res, nil
}
