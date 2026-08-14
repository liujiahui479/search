package relationscoredb

import (
	"context"
	"errors"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/thrift-go/search_feature_thrift"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type rpcKVV4 struct {
	featureCli search_feature_thrift.SearchFeatureService

	predictorCli serving.PredictServiceClient
}

func NewRPCKVV4(
	featureCli search_feature_thrift.SearchFeatureService,
	predictorCli serving.PredictServiceClient,
) *rpcKVV4 {
	return &rpcKVV4{
		featureCli:   featureCli,
		predictorCli: predictorCli,
	}
}

func (s *rpcKVV4) Get(ctx context.Context, titleIDs []Key) (map[Key]*item.Relation, error) {
	if len(titleIDs) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	statsd.TimeInMilliseconds("zplus_engine.rpc.zpredictor.get_relation_score.in", float64(len(titleIDs)))

	reqCtx, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("invalid relationscoredb context")
	}

	titles := make([]*item.Title, 0, len(titleIDs))

	titleIDIndex := make([]Key, 0, len(titleIDs))

	for _, titleID := range titleIDs {
		title, ok := reqCtx.Titles[titleID.TitleID]
		if !ok {
			continue
		}

		if title.IsDyn() &&
			(len(title.BertEmbedding) == 0 || len(title.Segment) == 0) {
			statsd.Increment("zplus_engine.relevance_rpc_kv.no_embedding.count")
			continue
		}

		titles = append(titles, title)
		titleIDIndex = append(titleIDIndex, titleID)
	}

	featureSet, err := s.getFeatureSet(ctx, buildFeatureRequest(reqCtx, titles))
	if err != nil {
		return nil, fmt.Errorf("get feature set: %w", err)
	}

	if featureSet == nil {
		return nil, errors.New("feature set is nil")
	}

	contents := featureSet.GetCandidateContent()
	if len(contents) != len(titleIDIndex) {
		return nil, fmt.Errorf("feature set candidate content %d not equal to titles %d", len(contents), len(titleIDIndex))
	}

	contents, titleIDIndex = filterInvalidFeature(contents, titleIDIndex)

	featureSet.CandidateContent = contents

	if len(titleIDIndex) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	request := &serving.PredictRequest{
		ModelName: RelevanceModuleName,
		Request:   featureSet,
	}
	response, err := s.predictorCli.PredictModel(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("predict relation score: %w", err)
	}

	if len(titleIDIndex) != len(response.Result) {
		return nil, fmt.Errorf("predicted %d not equal to titles %d", len(response.Result), len(titles))
	}

	result := make(map[Key]*item.Relation, len(titleIDs))

	for i, v := range response.Result {
		if len(v.GetScore()) > 0 {
			result[titleIDIndex[i]] = &item.Relation{
				RelationScore: v.Score[0],
				RelPredicted:  true,
			}
		}
	}

	statsd.TimeInMilliseconds("zplus_engine.rpc.zpredictor.get_relation_score.out", float64(len(result)))

	return result, nil
}

func (s *rpcKVV4) getFeatureSet(ctx context.Context, req *search_feature_thrift.SearchFeatureRequest) (*feature.FeatureSet, error) {
	statsd.TimeInMilliseconds("zplus_engine.depend.Service.adfeature.extract_feature.request.docs.num", float64(len(req.Docs)))

	res, err := s.featureCli.ExtractFeature(ctx, req)
	if err != nil {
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

func (s *rpcKVV4) Set(ctx context.Context, kvs map[Key]*item.Relation) error { return nil }

func (s *rpcKVV4) Del(ctx context.Context, keys []Key) error { return nil }
