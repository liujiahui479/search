package zplus

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/service"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	api "git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	query_profile "git.in.zhihu.com/pb-go/search-proto/query-profile"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame"
	"git.in.zhihu.com/zrec/zrec-framework/pkg/core/data_frame/consts"
	"github.com/gogo/protobuf/proto"
	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type SearchService struct {
	api.UnimplementedPromotionDeliverServiceServer

	scheduler service.GraphScheduler
}

func (s *SearchService) RegisterService(grpc grpc.ServiceRegistrar, scheduler service.GraphScheduler) {
	api.RegisterPromotionDeliverServiceServer(grpc, s)
	s.scheduler = scheduler
}

func (s *SearchService) GetPromotionContent(ctx context.Context, request *api.GetPromotionContentRequest) (*api.GetPromotionContentResponse, error) {

	frameContext, _ := s.getRuntimeModels(ctx, request)

	zagModel := s.generateZagModel(ctx, frameContext)

	s.setTransAbs(zagModel, request)

	return s.searchRunBySense(ctx, zagModel, s.selectGraph(frameContext, request))
}

func (s *SearchService) searchRunBySense(ctx context.Context, zagModel *model.FrameworkContext, sense string) (*api.GetPromotionContentResponse, error) {
	frameworkContext, err := s.scheduler.Run(ctx, sense, zagModel)
	if err != nil {
		return &api.GetPromotionContentResponse{}, err
	}
	response := frameworkContext.RequestContext.GetBizContext().Response

	if response == nil {
		return &api.GetPromotionContentResponse{}, errors.New("response is nil")
	}

	res, ok := response.(*api.GetPromotionContentResponse)

	if !ok {
		return &api.GetPromotionContentResponse{}, errors.New("response type err")
	}

	return res, nil
}

func (s *SearchService) selectGraph(frameContext *model.FrameRequestContext, request *api.GetPromotionContentRequest) string {

	if frameContext.GetBizContext().Preview != nil {
		statsd.Count(statsdRecallCidPreviewCount, int64(len(request.Contents)))
		return "preview"
	}

	if zplusContext.ZplusContext2(frameContext.GetBizContext().Pandora).NatureRecall.IsNatureRecall {
		statsd.Count(statsdRecallCidNaturalCount, int64(len(request.Contents)))
		return "nature"
	}

	statsd.Increment(statsdRecallWithTermReqCount)
	statsd.Increment(fmt.Sprintf(statisFlowSourceQPS, request.GetPlatform()))

	if frameContext.GetBizContext().ZoneID == modelZone.AdZoneAppFollowFeed {
		return "follow"
	}

	if frameContext.GetBizContext().ZoneID == modelZone.AdZoneSearch && os.Getenv("ZHIHU_UNIT_NAME") == "zplus-search" {
		return "search"
	}

	return "base"
}

func (s *SearchService) getRuntimeModels(ctx context.Context, request *api.GetPromotionContentRequest) (*model.FrameRequestContext, *model.FrameUser) {

	requestContext := s.getRuntimeContextModel(ctx, request)

	s.setLogParam(ctx, request, requestContext)

	frameUser := s.getRuntimeUserModel(ctx, request, requestContext)

	return requestContext, frameUser
}

func (s *SearchService) getRuntimeContextModel(ctx context.Context, request *api.GetPromotionContentRequest) *model.FrameRequestContext {
	clientVersion := request.Header[HeaderXAppVersion]

	var unmarshalQueryProfileSuccess bool
	queryProfile := &query_profile.QueryProfile{}
	if err := proto.Unmarshal(request.GetQueryProfile(), queryProfile); err != nil {
		log.Warn(ctx, "queryProfile unmarshal fail")
	} else {
		unmarshalQueryProfileSuccess = true
	}

	requestContext := data_frame.NewRequestContext[modelContext.Context, modelUser.User, modelItem.Item]()
	requestContext.GetCommonContext().SetServiceName("search")
	requestContext.GetCommonContext().SetRequestId(request.GetRequestId())
	requestContext.GetCommonContext().SetSysContext(ctx)
	requestContext.GetCommonContext().SetLimit(10)

	bizContext := &modelContext.Context{
		Headers:       request.Header,
		Preview:       s.preview(request.Header[HeaderXAdPreview], ParseZone(request.GetZone())),
		ZoneID:        ParseZone(request.GetZone()),
		ClientVersion: clientVersion,
		ContentMeta: &modelContext.ContentMeta{
			QuestionID: request.GetQuestionId(),
			AnswerID:   request.GetAnswerId(),
		},
		Sugar:        request.Header[HeaderXSuger],
		AppZa:        request.Header[HeaderXAppZa],
		PlatformType: int64(request.GetPlatform()),
		UserIP:       request.GetUserIp(),
		UserIPV4:     s.getUserIPV4(request),
		Pandora: &zplusContext.Context{
			RequestID:    request.GetRequestId(),
			Source:       int64(request.GetSource()),
			SecondBrush:  s.isSecondBrushesReq(request),
			NatureRecall: &zplusContext.NatureRecall{},
			Features: &zplusContext.FeatureSet{
				QueryInfo: &zplusContext.QueryInfo{
					Query:                     request.GetQuery(),
					QueryProfile:              queryProfile,
					KeXinQueryProfileBytes:    request.GetKeXinQueryProfile(),
					UnmarshalQueryInfoSuccess: unmarshalQueryProfileSuccess,
					BertEmbedding64d:          request.BertEmbedding_64D,
					BertEmbedding128d:         request.BertEmbedding_128D,
					QueryTerm:                 request.GetQueryTerm(),
					MainQueryTerm:             request.GetMainQueryTerm(),
				},
			},
			RecallLogTracing: &zplusContext.Tracing{
				RequestID:   request.GetRequestId(),
				AdZoneID:    zoneToString(request.GetZone()),
				Platform:    strconv.FormatInt(int64(request.GetPlatform()), 10),
				LoginUserID: strconv.FormatInt(request.GetMemberId(), 10),
				FilterInfo:  make(map[string]string, 128),
				Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
			},

			RequestStartIndex: request.GetStartIndex(),
			Limit:             int(request.GetLimit()),
		},
	}
	requestContext.SetBizContext(bizContext)

	if len(request.Contents) > 0 {
		zplusContext.ZplusContext2(bizContext.Pandora).NatureRecall = &zplusContext.NatureRecall{
			IsNatureRecall: true,
			Contents:       s.convertNatureContents(request.Contents),
		}
	} else {
		zplusContext.ZplusContext2(bizContext.Pandora).NatureRecall = &zplusContext.NatureRecall{
			IsNatureRecall: false,
			Contents:       make([]*zplusContext.ContentInfo, 0),
		}
	}

	if len(request.LoadedQueue) > 0 {
		zplusContext.ZplusContext2(bizContext.Pandora).LoadedQueue = s.convertNatureContents(request.LoadedQueue)
	}

	return requestContext
}

func (s *SearchService) getUserIPV4(request *api.GetPromotionContentRequest) string {
	xSuger := ParseXSuger(request.Header[HeaderXSuger])
	if xSuger != nil {
		return xSuger.IPV4
	}
	return ""
}

func (s *SearchService) getRuntimeUserModel(ctx context.Context, request *api.GetPromotionContentRequest, requestContext *model.FrameRequestContext) *model.FrameUser {
	var os int64
	if v, ok := request.Header[HeaderUserAgent]; ok {
		os, _ = modelContext.PlatformFromUserAgent(v)
	} else {
		os, _ = modelContext.PlatformFromUserAgent(request.GetUserAgent())
	}

	frameUser, ok := requestContext.GetCommonContext().GetLogicData(consts.User_key).(*model.FrameUser)
	if !ok {
		log.Fatal(ctx, "zagModel类型转换失败")
	}
	frameUser.SetMemberId(request.MemberId)
	frameUser.SetMemberHashId(request.GetMemberHashId())
	frameUser.SetClientId(request.GetClientId())

	appZa := ParseXAppZa(request.Header[HeaderXAppZa])
	xSuger := ParseXSuger(request.Header[HeaderXSuger])
	caids := make([]*user.CaidInfo, 0, 2)
	caids = append(caids, &user.CaidInfo{
		Caid: xSuger.CAID,
	})

	bizUser := &modelUser.User{
		Area:     request.GetArea(),
		LiveArea: request.GetLiveArea(),
		Age:      request.GetAge(),
		Gender:   user.Gender(request.GetGender()),
		DeviceInfo: &user.DeviceInfo{
			OS:           appZa.OS,
			Model:        appZa.Model,
			VersionName:  appZa.VersionName,
			VersionCode:  appZa.VersionCode,
			ScreenWidth:  appZa.Width,
			ScreenHeight: appZa.Height,
			Brand:        appZa.Brand,
			DeviceType:   appZa.DeviceType,
			Installer:    appZa.Installer,
			OperatorType: appZa.OperatorType,
			Product:      appZa.Product,

			IMEI:       xSuger.IMEI,
			OAID:       xSuger.OAID,
			OAIDH:      xSuger.OAIDH,
			IDFA:       xSuger.IDFA,
			AAID:       xSuger.AAID,
			AndroidID:  xSuger.AndroidID,
			LNGLAT:     xSuger.LngLat,
			LNGLATTime: xSuger.LngLatTime,
			IdfaSrc:    xSuger.IdfaSrc,
			CAIDs:      caids,

			PlatformOS: os,
		},
		Pandora: &zplusUser.User{
			UserInterest: &zplusUser.Interest{
				TopicIds:        request.TopicIds,
				UserIndustryIds: request.UserIndustryIds,
				UserProfile:     request.UserProfile,
			},
			AbID: zplusUser.AbID{
				ClientID: request.GetClientId(),
				MemberID: uint64(request.GetMemberId()),
			},
		},
	}
	frameUser.SetBizUser(bizUser)

	return frameUser
}

func (s *SearchService) generateZagModel(ctx context.Context, requestContext *model.FrameRequestContext) *model.FrameworkContext {
	frameworkContext := model.NewFrameworkContext(requestContext)
	return frameworkContext
}

func (s *SearchService) setLogParam(ctx context.Context, request *api.GetPromotionContentRequest, requestCtx *model.FrameRequestContext) {
	actionType := actionTypeRequest

	v, ok := ctx.Value(FlowTagHeader).(string)
	if ok && v == "1" {
		actionType = "ft_" + actionTypeRequest
	}
	modelCtx := requestCtx.GetBizContext()
	bizContext := zplusContext.ZplusContext2(modelCtx.Pandora)

	bizContext.ActionType = actionType

	xExternalSource := request.Header["X-external-source"]
	xExternalSourceDefault := request.Header["x-external-source"]
	if xExternalSource != "" {
		bizContext.XExternalSource = xExternalSource
	} else {
		bizContext.XExternalSource = xExternalSourceDefault
	}

	ua := request.GetUserAgent()
	if ua == "" {
		ua = request.Header["user-agent"]
	}
	modelCtx.UserAgent = ua

	if request.Contents != nil {
		data, err := json.Marshal(&request.Contents)
		if err == nil {
			bizContext.Features.ContentsStr = string(data)
		}
	}
	bizContext.TopicIDs = ArrayInt64ToString(request.GetTopicIds(), ",")
	bizContext.UUID = uuid.New().String()
	modelCtx.Timestamp = time.Now()

	searchWordBayesL1 := make(map[string]string, 10)
	queryProfile := bizContext.Features.QueryInfo.QueryProfile
	if queryProfile.GetCategoryInfo() != nil && queryProfile.GetCategoryInfo().GetBayesL1() != nil &&
		len(queryProfile.GetCategoryInfo().GetBayesL1()) > 0 && queryProfile.GetCategoryInfo().GetBayesL1()[0] != nil {
		searchWordBayesL1["search_word_bayes_l1"] = queryProfile.GetCategoryInfo().GetBayesL1()[0].Name
	}
	SearchWordBayesL1Str, _ := json.Marshal(searchWordBayesL1)
	bizContext.Features.SearchWordBayesL1Str = string(SearchWordBayesL1Str)
}

func (s *SearchService) setTransAbs(frameworkContext *model.FrameworkContext, param *api.GetPromotionContentRequest) {
	if param.Header == nil {
		return
	}
	header := param.GetHeader()
	if _, ok := header[rsCmstFeedYb]; ok {
		frameworkContext.RequestContext.GetCommonContext().PutAbMap(rsCmstFeedYb, header[rsCmstFeedYb])
	}
}

func (s *SearchService) convertNatureContents(contents []*api.ContentInfo) []*zplusContext.ContentInfo {
	res := make([]*zplusContext.ContentInfo, 0)
	for _, item := range contents {
		temp := &zplusContext.ContentInfo{
			DynamicID:      item.DynamicId,
			DynamicTitleID: item.DynamicTitleId,
			SearchScore:    item.SearchScore,
			DocID: &content.DocIdentity{
				Id:      item.ContentId,
				DocType: convertContentType(item.ContentType),
			},
		}
		res = append(res, temp)
	}
	return res
}

func (s *SearchService) isSecondBrushesReq(param *api.GetPromotionContentRequest) bool {
	return param.GetStartIndex() != 0
}

func (s *SearchService) preview(previewStr string, zoneID int64) *modelContext.Preview {
	if previewStr == "" {
		return nil
	}
	p := &modelContext.Preview{}
	if err := modelContext.NewURL(previewStr).Unmarshal(p, ""); err != nil {
		return nil
	}
	if p.AdZoneID != zoneID {
		return nil
	}
	return p
}

const (
	statsdRecallCidNaturalCount string = "zplus_search.recall.cid.natural.count"
	statsdRecallCidPreviewCount string = "zplus_search.recall.cid.preview.count"

	statsdRecallWithTermReqCount string = "zplus_search.recall.with.term.Req.count"
	StatsdAllTime                string = "zplus_search.use_time.%s.all"
	statisFlowSourceQPS          string = "zplus_search.statis_flow_source_qps.%s.count"
)

const (
	rsCmstFeedYb = "rs_cmst_feed_yb"
)

const (
	actionTypeRequest string = "request"
)

type FlowType string

const FlowTagHeader FlowType = "baggage-flow-tag"

const (
	HeaderXSuger       string = "x-suger"
	HeaderXAppZa       string = "x-app-za"
	HeaderXNetWorkType string = "x-network-type"
	HeaderReferer      string = "referer"
	HeaderUserAgent    string = "user-agent"
	HeaderXZaRequestID string = "x-za-request-id"
	HeaderXAppVersion  string = "x-app-version"
	HeaderXAdPreview   string = "x-ad-preview"
)
