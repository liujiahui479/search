package relationscoredb

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	pbServing "git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	query_profile "git.in.zhihu.com/pb-go/search-proto/query-profile"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/thrift-go/search_feature_thrift"
	rescoreThrift "git.in.zhihu.com/thrift-go/search_rescore_thrift"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type rpcv2 struct {
	adFeatureCli  search_feature_thrift.SearchFeatureService
	zpredictorCli pbServing.PredictServiceClient
	configTag     string
}

func (r *rpcv2) Get(ctx context.Context, keys []Key) (map[Key]*item.Relation, error) {
	if len(keys) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	reqCtx, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("GetAdFeatureContext error")
	}
	res := make(map[Key]*item.Relation, len(keys))
	dts := make([]*item.Title, 0, len(keys))
	for _, k := range keys {
		dt, ok := reqCtx.Titles[k.TitleID]
		if !ok {
			return nil, fmt.Errorf("GetAdFeatureContext error, titleID: %s", k.TitleID)
		}
		dts = append(dts, dt)
	}

	req, err := r.buildAdFeatureRequest(ctx, reqCtx, dts)
	if err != nil {
		return nil, err
	}

	featureSet, err := r.getAdFeatureSet(ctx, req)
	if err != nil {
		return nil, err
	}

	correct, reason := r.checkFeatureSet(ctx, featureSet, dts)
	for _, k := range keys {
		res[k] = &item.Relation{
			RelFsCorrect: correct,
			Reason:       reason,
		}
	}
	if !correct {
		return res, nil
	}

	request := &pbServing.PredictRequest{
		ModelName: RelevanceModuleNameV2,
		Request:   featureSet,
	}

	predictRes, err := r.zpredictorCli.PredictModel(ctx, request)
	if err != nil {
		return res, err
	}

	if len(dts) != len(predictRes.Result) {
		log.Warnf(ctx, "[RpcCallErr] search RelevanceRPCImpl len(cts): %d != len(response.Result): %d", len(dts), len(predictRes.Result))
		return nil, fmt.Errorf("search relevance RelevanceRPCImpl  len(cts) != len(response.Result)")
	}

	for i, result := range predictRes.Result {
		relation := res[keys[i]]
		if len(result.GetScore()) > 0 {
			relation.RelPredicted = true
			relation.RelationScore = result.Score[0]
			relation.ContentRelateScore = result.Score[1]
			relation.TCRelateScore = result.Score[2]
			relation.IsSameRelModel = true
		}
		res[keys[i]] = relation
	}

	return res, nil
}

func (r *rpcv2) Set(ctx context.Context, kvs map[Key]*item.Relation) error {

	panic("implement me")
}

func (r *rpcv2) Del(ctx context.Context, keys []Key) error {

	panic("implement me")
}

func NewRPCV2(adFeatureCli search_feature_thrift.SearchFeatureService, zpredictorCli pbServing.PredictServiceClient, configTag string) *rpcv2 {
	return &rpcv2{
		adFeatureCli:  adFeatureCli,
		zpredictorCli: zpredictorCli,
		configTag:     configTag,
	}
}

func (r *rpcv2) buildAdFeatureRequest(_ context.Context, reqCtx *Context, dts []*item.Title) (*search_feature_thrift.SearchFeatureRequest, error) {
	var qpResponse query_profile.QpResponse
	qpResponse.QueryProfile = reqCtx.QueryProfile
	queryInfo := buildQueryInfo(reqCtx)
	docs := make([]*rescoreThrift.Doc, 0)

	for _, dt := range dts {

		var parentID int64 = 0
		docType := dt.ContentDoc.DocType
		if docType == content.DocType_Answer {
			parentID = dt.QuestionID
		}

		strParentID := strconv.FormatInt(parentID, 10)

		if dt.IsDynamic == 0 {
			docs = append(docs, &rescoreThrift.Doc{
				ID:           strconv.FormatInt(dt.ContentDoc.Id, 10),
				DocType:      DocType2Enum(docType),
				ParentID:     &strParentID,
				IsMultiTitle: false,
			})
		} else {
			docs = append(docs, &rescoreThrift.Doc{
				ID:             strconv.FormatInt(dt.ContentDoc.Id, 10),
				DocType:        DocType2Enum(docType),
				ParentID:       &strParentID,
				IsMultiTitle:   true,
				RawTitle:       dt.Title,
				BertCompVector: dt.BertEmbedding,
				TermWordsBytes: dt.Segment,
			})
		}
	}

	request := search_feature_thrift.NewSearchFeatureRequest()
	request.Docs = docs
	request.Query = queryInfo
	request.Caller = RelevanceFeatureNameV2
	request.FeatureTypes = []rescoreThrift.FeatureType{rescoreThrift.FeatureType_RELEVANCE_DNN, rescoreThrift.FeatureType_RELEVANCE_GBM}

	return request, nil
}

func (r *rpcv2) getAdFeatureSet(ctx context.Context, req *search_feature_thrift.SearchFeatureRequest) (*feature.FeatureSet, error) {
	res, err := r.adFeatureCli.ExtractFeature(ctx, req)
	if err != nil {
		statsd.Increment(fmt.Sprintf(StatsdRelateCount, "extract_feature_error", r.configTag))
		return nil, err
	}
	if res.IsFailed || len(res.FeatureSchemaBytes) == 0 {
		return nil, errors.New("ExtractFeature is failed")
	}

	var featureSet feature.FeatureSet
	if err = proto.Unmarshal(res.FeatureSchemaBytes, &featureSet); err != nil {
		return nil, err
	}
	return &featureSet, nil
}

func (r *rpcv2) checkFeatureSet(_ context.Context, fs *feature.FeatureSet, dts []*item.Title) (bool, string) {
	if fs == nil {
		return false, "fs_nil"
	}
	if len(fs.CandidateContent) != len(dts) {
		return false, "len_not_equal"
	}
	for _, value := range fs.CandidateContent {
		result, reason := checkCommonFeature(value)
		if !result {

			return false, reason
		}

		if value.SearchDocInfo.DocContentInfo == nil || value.SearchDocInfo.DocContentInfo.BpeSegments == nil {
			return false, "value.SearchDocInfo.DocContentInfo_nil"
		}
	}

	if fs.Context.Search == nil || fs.Context.Search.QueryInfo == nil || fs.Context.Search.QueryInfo.Segments == nil || fs.Context.Search.QueryInfo.Segments.BpeSegments == nil {
		return false, "fs.Context.Search_nil"
	}

	return true, "true"
}
