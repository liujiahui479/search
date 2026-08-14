package relationscoredb

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/thrift-go/search_feature_thrift"
	"github.com/chenyanchen/db"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/titlefeaturedb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type rpcKVV3 struct {
	featureBatchKV db.BatchKV[string, *titlefeaturedb.Feature]

	featureCli search_feature_thrift.SearchFeatureService

	predictorCli serving.PredictServiceClient
}

func NewRPCKVV3(
	featureBatchKV db.BatchKV[string, *titlefeaturedb.Feature],
	featureCli search_feature_thrift.SearchFeatureService,
	predictorCli serving.PredictServiceClient,
) *rpcKVV3 {
	return &rpcKVV3{
		featureBatchKV: featureBatchKV,
		featureCli:     featureCli,
		predictorCli:   predictorCli,
	}
}

func (s *rpcKVV3) Get(ctx context.Context, titleIDs []Key) (map[Key]*item.Relation, error) {
	if len(titleIDs) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	reqCtx, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("invalid relationscoredb context")
	}

	features, err := s.getTitleFeature(ctx, titleIDs)
	if err != nil {
		return nil, fmt.Errorf("get title feature: %w", err)
	}

	titles := make([]*item.Title, 0, len(titleIDs))

	titleIDIndex := make([]Key, 0, len(titleIDs))

	for _, titleID := range titleIDs {
		title, ok := reqCtx.Titles[titleID.TitleID]
		if !ok {
			continue
		}

		feature, ok := features[title.Title]
		if !ok {
			continue
		}

		if title.IsDyn() &&
			(len(feature.Embedding) == 0 || len(feature.Segment) == 0) {
			continue
		}

		title.BertEmbedding = feature.Embedding
		title.Segment = feature.Segment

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

	return result, nil
}

func filterInvalidFeature(contents []*feature.ContentInfo, titleIDIndex []Key) ([]*feature.ContentInfo, []Key) {

	newContents := make([]*feature.ContentInfo, 0, len(contents))
	newTitleIDIndex := make([]Key, 0, len(titleIDIndex))
	for i := 0; i < len(contents); i++ {
		content := contents[i]
		pairInfo := content.GetSearchDocInfo().GetQueryDocPairInfo()
		if math.IsNaN(float64(pairInfo.GetQueryTitleMatchData().GetBm25Title())) {
			continue
		}
		bertRel := pairInfo.GetQueryDocBertSim().GetBertRel()
		if math.IsNaN(float64(bertRel)) || bertRel == 0 {
			continue
		}
		newContents = append(newContents, content)
		newTitleIDIndex = append(newTitleIDIndex, titleIDIndex[i])
	}

	return newContents, newTitleIDIndex
}

func (s *rpcKVV3) getTitleFeature(ctx context.Context, titleIDs []Key) (map[string]*titlefeaturedb.Feature, error) {
	reqCtx, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("invalid relationscoredb context")
	}

	titles := make([]string, 0, len(titleIDs))
	for _, titleID := range titleIDs {
		title, ok := reqCtx.Titles[titleID.TitleID]
		if !ok {
			return nil, errors.New("invalid title id")
		}

		titles = append(titles, title.Title)
	}

	sort.Strings(titles)
	titles = slices.Compact(titles)

	features, err := s.featureBatchKV.Get(ctx, titles)
	if err != nil {
		return nil, fmt.Errorf("get title feature: %w", err)
	}

	return features, nil
}

func (s *rpcKVV3) getFeatureSet(ctx context.Context, req *search_feature_thrift.SearchFeatureRequest) (*feature.FeatureSet, error) {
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

func (s *rpcKVV3) Set(ctx context.Context, kvs map[Key]*item.Relation) error { return nil }

func (s *rpcKVV3) Del(ctx context.Context, keys []Key) error { return nil }
