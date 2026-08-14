package zrecall

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	content1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/query"
	fsServing "git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	zs "git.in.zhihu.com/thrift-go/zrecall_service_thrift"
)

const (
	retrievalRetrievaltypeDssmPrerankName = "zplus_search_prerank_t4_embedding_retrieval"
	isControlRetrievalNumByClient         = "1"
	seedMultiTime                         = "1.2"
	retrievalNum200                       = 200
	retrievalNum100                       = 100
)

// @TYPE: recall
type ZrecallGrpcLogic struct {
	*recall.Logger
	Client        fsServing.RecallServiceClient `inject:"zrecallGrpcService"`
	RecallType    zplusItem.RecallType
	RecallTypeInt int64 `inject:"recallType"`
	RecallNum     int   `option:"RecallNum"`
}

func (r *ZrecallGrpcLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.realRecall
	r.RecallType = zplusItem.RecallType(r.RecallTypeInt)
	if r.RecallType == zplusItem.RecalltypeUnknown {
		log.Warn(context.Background(), "recall type unknown")
	}
	return r, nil
}

func (r *ZrecallGrpcLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	items := make([]*model.FrameItem, 0, 100)
	retrievalNum := r.getRetrievalNum()
	request := r.buildRequest(ctx, requestCtx, user, retrievalNum)

	response, err := r.Client.Recall(ctx, request)
	if err != nil {
		return items, fmt.Errorf("zrecall rpc error: %w,recalltype:%d ", err, r.RecallType)
	}

	items = parseZRecallResponse(ctx, requestCtx, response, r.RecallType, retrievalNum)

	statsd.TimeInMilliseconds(strings.Join([]string{"zplus_engine.retrieval_num.stat", r.RecallType.String()}, "."), float64(len(items)))
	return items, nil
}

func (r *ZrecallGrpcLogic) getRetrievalNum() int32 {
	if r.RecallNum > 0 {
		return int32(r.RecallNum)
	}
	if r.RecallTypeInt == int64(zplusItem.RecalltypeDssmPrerank) {
		return retrievalNum200
	}
	return retrievalNum100
}

func (r *ZrecallGrpcLogic) buildRequest(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, recallRequestNum int32) *fsServing.RecallRequest {
	request := &fsServing.RecallRequest{}
	request.UserId = user.MemberId()

	r.buildRetrievalParam(ctx, requestCtx, user, request, recallRequestNum)

	if r.RecallTypeInt == int64(zplusItem.RecalltypeDssmPrerank) {

	} else {
		r.buildFeatureSet(ctx, requestCtx, user, request)
	}

	return request
}

func (r *ZrecallGrpcLogic) buildRetrievalParam(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, request *fsServing.RecallRequest, recallRequestNum int32) {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	if r.RecallTypeInt == int64(zplusItem.RecalltypeDssmPrerank) {
		tempTransFields := map[string][]byte{zs.CONTROL_PARAM_KEY_IS_FORCE_LIMIT_NUMBER: []byte(isControlRetrievalNumByClient), zs.CONTROL_PARAM_KEY_MULTI_TOPK_TIME: []byte(seedMultiTime)}
		request.RecallerParam = append(request.RecallerParam,
			&fsServing.RecallerParam{
				Name:         retrievalRetrievaltypeDssmPrerankName,
				LimitNumber:  recallRequestNum,
				ControlParam: &fsServing.ControlParam{TransFields: tempTransFields},
				EmbeddingParam: []*fsServing.EmbeddingParam{
					{
						EmbeddingModelName:    bizContext.Features.QueryInfo.PrerankModelNameVersion,
						EmbeddingModelVersion: bizContext.Features.QueryInfo.PrerankModelNameVersion,
						Embedding:             bizContext.Features.QueryInfo.PrerankQueryEmbedding,
					},
				},
			})
	}
}

func (r *ZrecallGrpcLogic) buildFeatureSet(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, request *fsServing.RecallRequest) {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	request.RequestContent = &feature.ContentInfo{
		Query: &query.QueryInfo{
			QueryProfile: bizContext.Features.QueryInfo.QueryProfile,
			Query:        bizContext.Features.QueryInfo.QueryTerm,
		},
		ZplusSearchContent: &content1.ZplusSearch{
			Content: &content1.ZplusSearchItem{
				Vector_64D: &common.Vector{
					Values: Float64SliceToFloat32Slice(bizContext.Features.QueryInfo.BertEmbedding64d),
				},
				Vector_128D: &common.Vector{
					Values: Float64SliceToFloat32Slice(bizContext.Features.QueryInfo.BertEmbedding128d),
				},
			},
		},
		Meta: &content1.ContentMeta{
			Title: bizContext.Features.QueryInfo.Query,
		},
	}
	if r.RecallType == zplusItem.RecalltypePhrase || r.RecallType == zplusItem.RecalltypeAccurate {
		request.RequestContent.Query.Query = bizContext.Features.QueryInfo.QueryTerm
	}
	queryInfo := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo
	embedding128 := Float64SliceToFloat32Slice(queryInfo.BertEmbedding128d)
	embedding64 := Float64SliceToFloat32Slice(queryInfo.BertEmbedding64d)
	chinessNum := parseChineseCount(queryInfo.Query)
	lengthType := getParamLengType(chinessNum)
	query := &feature.Query{
		EmbeddingDim_128: &common.Vector{
			Values: embedding128,
		},
		EmbeddingDim_64: &common.Vector{Values: embedding64},
		Query:           queryInfo.Query,
		QueryChineseNum: int64(chinessNum),
		QueryLengthType: lengthType,
	}
	featureSet := &feature.FeatureSet{
		User: &feature.UserInfo{
			Query: query,
		},
	}

	if featureSet != nil {
		if featureSet.Context != nil {
			request.ContextInfo = featureSet.Context
		}
		if featureSet.User != nil {
			request.UserInfo = featureSet.User
		}
	}
}
