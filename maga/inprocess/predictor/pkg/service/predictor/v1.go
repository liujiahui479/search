package predictor

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	api "git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	zagMap "git.in.zhihu.com/zrec/zag-driver/pkg/core/driver"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/tools/safe_group"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type zagDriver = *zagMap.ZagDriverImpl[model.FrameworkContext]

type v1 struct {
	api.UnimplementedPredictorServer

	defaultDriver zagDriver

	driverMap map[int32]zagDriver
}

func NewV1(defaultDriver zagDriver, driverMap map[int32]zagDriver) (*v1, error) {
	if defaultDriver == nil {
		return nil, fmt.Errorf("default driver is required")
	}

	return &v1{
		defaultDriver: defaultDriver,
		driverMap:     driverMap,
	}, nil
}

func (p *v1) Predict(ctx context.Context, request *api.PredictRequest) (*api.PredictResponse, error) {
	businessName := "predict"

	frameworkContext := buildZagFrameworkContext(ctx, request)

	driver := p.defaultDriver

	if isRunNewGraph(request) {
		driver = p.driverMap[zhimengZone]
		businessName = "predict10005"
		frameworkContext.RequestContext.GetCommonContext().SetServiceName(businessName)
	}

	return runZag(ctx, driver, frameworkContext, businessName)
}

const (
	targetTypeQuickApp = "quickapp"
	zhimengZone        = 10005
)

func isRunNewGraph(request *api.PredictRequest) bool {
	var isQuackAppItem bool
	if len(request.GetAds()) > 0 && request.Ads[0].TargetType == targetTypeQuickApp {
		isQuackAppItem = true
	}

	var isZhiMengZone bool = request.GetContext().GetAdZoneId() == zhimengZone

	return isQuackAppItem && isZhiMengZone
}

func buildZagFrameworkContext(ctx context.Context, request *api.PredictRequest) *model.FrameworkContext {

	bizContext := ctx.Value(model.ContextCtxKey).(*modelContext.Context)
	bizUser := ctx.Value(model.UserCtxKey).(*modelUser.User)

	requestContext := model.NewFrameRequestContext()
	requestContext.SetBizContext(bizContext)
	commonRequestContext := requestContext.GetCommonContext()
	commonRequestContext.SetServiceName("predictor")
	commonRequestContext.SetRequestId(request.GetSessionId())
	commonRequestContext.SetSysContext(ctx)
	commonRequestContext.SetLimit(10)

	user, ok := commonRequestContext.GetLogicData(model.FrameUserKey).(*model.FrameUser)
	if !ok {
		panic("zagModel类型转换失败")
	}

	user.DataMap().SetMap(ctx, "items", buildItems(ctx, request))

	user.SetBizUser(bizUser)

	requestContext.DataMap().SetInt32(ctx, plutusModel.ZoneID, request.Context.AdZoneId)
	statsd.Increment(fmt.Sprintf("plutus-predictor.AdZoneId.%d", request.Context.AdZoneId))
	requestContext.DataMap().SetMap(ctx, util.Exps, request.GetExps())
	requestContext.DataMap().SetString(ctx, util.Query, request.Context.GetQuery().GetRawQuery())
	requestContext.DataMap().SetList(ctx, util.QueryEmb128d, request.Context.GetQuery().GetQueryBertD128())
	requestContext.DataMap().SetList(ctx, util.QueryTerms, request.Context.GetQuery().GetWords())
	requestContext.DataMap().SetList(ctx, util.QueryEmb64d, request.Context.GetQuery().GetQueryBertD64())
	requestContext.DataMap().SetInt64(ctx, util.TimeStamp, request.Context.Timestamp)
	requestContext.DataMap().SetInt32(ctx, util.PlatForm, int32(request.Context.Platform))
	requestContext.DataMap().SetString(ctx, util.ScreenWidth, request.Context.ScreenWidth)
	requestContext.DataMap().SetString(ctx, util.ScreenHeight, request.Context.ScreenHeight)
	requestContext.DataMap().SetInt32(ctx, util.NetworkType, request.Context.NetworkType)
	requestContext.DataMap().SetString(ctx, util.DeviceType, request.Context.DeviceType)
	requestContext.DataMap().SetString(ctx, util.Manufacturer, request.Context.Manufacturer)
	requestContext.DataMap().SetString(ctx, util.IP, request.Context.Ip)
	requestContext.DataMap().SetString(ctx, util.OSRelease, request.Context.OsRelease)
	requestContext.DataMap().SetInt32(ctx, util.PageIndex, request.Context.PageIndex)
	requestContext.DataMap().SetString(ctx, util.DeviceModel, request.Context.DeviceModel)
	requestContext.DataMap().SetString(ctx, util.QuestionId, request.Context.GetContentContext().GetQuestionId())
	requestContext.DataMap().SetString(ctx, util.AnswerId, request.Context.GetContentContext().GetAnswerId())

	requestContext.DataMap().SetString(ctx, util.AppId, request.Context.AppId)
	requestContext.DataMap().SetString(ctx, util.BundleId, request.Context.BundleId)
	requestContext.DataMap().SetString(ctx, util.AppVersion, request.Context.AppVersion)
	requestContext.DataMap().SetString(ctx, util.SlotId, request.Context.SlotId)
	requestContext.DataMap().SetString(ctx, util.SourceType, request.Context.SourceType)
	requestContext.DataMap().SetString(ctx, util.Carrier, request.Context.Carrier)

	util.SetGF(ctx, requestContext)

	user.DataMap().SetInt64(ctx, plutusModel.MemberID, request.GetUser().GetUserId())
	user.DataMap().SetInt64(ctx, util.BrushNum, request.GetUser().GetBrushNum())
	user.DataMap().SetInt32(ctx, util.CityCode, request.GetUser().GetCityCode())
	user.DataMap().SetString(ctx, util.Gender, request.GetUser().GetGender())
	user.DataMap().SetInt32(ctx, util.UserLevel, request.GetUser().GetUserLevel())
	user.DataMap().SetString(ctx, util.ClientID, request.GetUser().GetClientId())
	user.DataMap().SetString(ctx, plutusModel.ClientID, request.GetUser().GetClientId())
	user.DataMap().SetString(ctx, util.MemberHashID, request.GetUser().GetMemberHashId())

	user.DataMap().SetString(ctx, util.Oaid, request.GetUser().GetOaid())
	user.DataMap().SetString(ctx, util.Imei, request.GetUser().GetImei())
	user.DataMap().SetString(ctx, util.Idfa, request.GetUser().GetIdfa())
	user.DataMap().SetString(ctx, util.Caid1, request.GetUser().GetCaid1())
	user.DataMap().SetString(ctx, util.Caid2, request.GetUser().GetCaid2())
	user.DataMap().SetString(ctx, util.IdfaMd5, request.GetUser().GetIdfaMd5())
	user.DataMap().SetString(ctx, util.OaidMd5, request.GetUser().GetOaidMd5())
	user.DataMap().SetString(ctx, util.UserAgent, request.GetUser().GetUserAgent())
	user.DataMap().SetList(ctx, util.AppList, request.GetUser().GetAppList())
	user.DataMap().SetList(ctx, util.CrowTagList, request.GetUser().GetCrowTagList())
	user.DataMap().SetInt64(ctx, util.OneId, request.GetUser().GetOneId())

	user.SetMemberId(request.GetUser().GetUserId())
	user.SetClientId(request.GetUser().GetClientId())

	topicInterests := make([]*ad.IntPairDouble, 0, len(request.User.GetTopicDegree()))
	for k := range request.User.GetTopicDegree() {
		kk, err := strconv.ParseInt(k, 10, 64)
		v := request.User.GetTopicDegree()[k]
		if err != nil {
			continue
		}
		topicInterests = append(topicInterests, &ad.IntPairDouble{Key: &kk, Value: &v})
	}
	sort.SliceStable(topicInterests, func(i, j int) bool {
		return *topicInterests[i].Value > *topicInterests[j].Value
	})
	if len(topicInterests) > 20 {
		topicInterests = topicInterests[:20]
	}
	user.DataMap().SetMap(ctx, util.TopicInterests, topicInterests)

	return model.NewFrameworkContext(requestContext)
}

func buildItems(ctx context.Context, request *api.PredictRequest) []*model.FrameItem {
	ads := request.GetAds()

	items := make([]*model.FrameItem, 0, len(ads))
	for _, ad := range ads {
		items = append(items, buildItem(ctx, ad))
	}

	return items
}

func buildItem(ctx context.Context, ad *api.Ad) *model.FrameItem {
	item := model.NewFrameBizItemRow()

	itemsMap := ctx.Value(model.ItemsCtxKey).(model.ItemsMapValueType)
	bizItem, ok := itemsMap[int64(ad.GetCreativeId())]
	if !ok {
		log.Errorf(ctx, "build item fail, ad:%v", ad)
	}
	item.SetBizItem(bizItem)

	item.GetCommonItem().SetId(&content.DocIdentity{
		DocType: content.DocType_Ad,
		Id:      int64(ad.GetCreativeId()),
	})
	item.SetInt32(ctx, plutusModel.AdID, ad.GetAdId())
	item.SetFloat32(ctx, util.BidPrice, ad.GetBidPrice())
	item.SetInt32(ctx, util.CostType, ad.GetCostType())
	statsd.Increment(fmt.Sprintf("plutus-predictor.cost_type_count.%d.count", ad.GetCostType()))
	item.SetInt64(ctx, util.ProductIDLong, ad.GetProductUid())
	item.SetInt32(ctx, plutusModel.CreativeID, ad.GetCreativeId())
	item.SetInt64(ctx, util.IndustryID, ad.GetIndustryId())
	item.SetInt64(ctx, util.ProductID, ad.GetProductId())
	item.SetInt64(ctx, util.AdvertiserID, ad.GetUserId())
	item.SetInt64(ctx, util.CampaignID, ad.GetCampaignId())
	item.SetString(ctx, util.TargetType, ad.GetTargetType())
	item.SetString(ctx, util.ProductName, ad.GetProductName())
	item.SetInt64(ctx, util.TemplateID, ad.GetTemplateId())
	item.SetInt32(ctx, util.OcpxGoal, ad.GetOcpxGoal())
	item.SetInt64(ctx, util.VideoIDHorizontal, ad.GetVideoIdHorizontal())
	item.SetInt64(ctx, util.VideoIDVertical, ad.GetVideoIdVertical())
	item.SetFloat32(ctx, util.BidOfCpa, ad.GetBidOfCpa())
	item.SetString(ctx, util.CreativeTitle, ad.GetCreativeTitle())
	item.SetString(ctx, util.CreativeDescription, ad.GetCreativeDescription())
	item.SetString(ctx, util.CreativeImageToken, ad.GetCreativeImageToken())
	return item
}

func runZag(
	ctx context.Context,
	driver zagDriver,
	frameworkContext *model.FrameworkContext,
	businessName string,
) (*api.PredictResponse, error) {

	resultChan, err := driver.Run(ctx, frameworkContext, businessName, 10*1000)
	if err != nil {
		return nil, fmt.Errorf("zag run failed: %w", err)
	}

	var (
		resp *api.PredictResponse
		ok   bool
	)

	err = safe_group.SafeRun(func() error {
		for {
			select {
			case nodeName := <-resultChan:
				if nodeName == "responseBuilder" {
					bizContext := frameworkContext.RequestContext.GetBizContext()
					predictorContext := bizContext.Pandora.(*plutusContext.Context)
					resp, ok = predictorContext.PredictorResponse.(*api.PredictResponse)
					if !ok {
						log.Fatal(ctx, "响应类型转化失败")
					}
					return nil
				}

				log.Infof(ctx, "other signal node, %s", nodeName)

			case <-ctx.Done():
				log.Info(ctx, "zag timeout")
				return fmt.Errorf("plutus-predictor timeout")
			}
		}
	}, "wait-done")

	gf := util.GetGF(ctx, frameworkContext.RequestContext)
	go gf.Flush()

	return resp, err
}
