package relationscoredb

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	query_profile "git.in.zhihu.com/pb-go/search-proto/query-profile"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/thrift-go/search_feature_thrift"
	"git.in.zhihu.com/thrift-go/search_qu_thrift"
	rescoreThrift "git.in.zhihu.com/thrift-go/search_rescore_thrift"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RelationScoreContextKeyType string

type rpcV1 struct {
	featureCli   search_feature_thrift.SearchFeatureService
	predictorCli serving.PredictServiceClient
	configTag    string
}

func NewRPCV1(adFeatureCli search_feature_thrift.SearchFeatureService, zpredictorCli serving.PredictServiceClient, configTag string) *rpcV1 {
	return &rpcV1{
		featureCli:   adFeatureCli,
		predictorCli: zpredictorCli,
		configTag:    configTag,
	}
}

func (r *rpcV1) Get(ctx context.Context, keys []Key) (map[Key]*item.Relation, error) {
	if len(keys) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	reqCtx, ok := FromContext(ctx)
	if !ok {
		return map[Key]*item.Relation{}, errors.New("GetAdFeatureContext error")
	}

	res := make(map[Key]*item.Relation, len(keys))
	titles := make([]*item.Title, 0, len(keys))
	for _, k := range keys {
		title, ok := reqCtx.Titles[k.TitleID]
		if !ok {
			return res, fmt.Errorf("GetAdFeatureContext error, titleID: %s", k.TitleID)
		}
		titles = append(titles, title)
	}

	featureSet, err := r.getFeatureSet(ctx, buildFeatureRequest(reqCtx, titles))

	correct, reason := r.checkFeatureSet(featureSet, titles)
	for _, k := range keys {
		res[k] = &item.Relation{
			RelFsCorrect: correct,
			Reason:       reason,
		}
	}
	const prefix = "zplus_engine.fill_resp.stat"
	const sep = "."
	statsd.Increment(strings.Join([]string{prefix, "fs_rpc_reason", replaceBrackets(reason)}, sep))
	if err != nil {
		statsd.Increment(strings.Join([]string{prefix, "fs_rpc_err"}, sep))
	}

	if err != nil {
		return res, err
	}

	if !correct {
		return res, nil
	}

	request := &serving.PredictRequest{
		ModelName: RelevanceModuleName,
		Request:   featureSet,
	}
	predictRes, err := r.predictorCli.PredictModel(ctx, request)
	if err != nil {
		return res, err
	}

	if len(titles) != len(predictRes.Result) {
		log.Warnf(ctx, "[RpcCallErr] search RelevanceRPCImpl len(cts): %d != len(response.Result): %d", len(titles), len(predictRes.Result))
		return res, fmt.Errorf("search relevance RelevanceRPCImpl  len(cts) != len(response.Result)")
	}

	for i, result := range predictRes.Result {
		relation := res[keys[i]]
		if len(result.GetScore()) > 0 {
			relation.RelPredicted = true
			relation.RelationScore = result.Score[0]
			relation.IsSameRelModel = false
		}
		res[keys[i]] = relation
	}

	return res, nil
}

func (r *rpcV1) Set(ctx context.Context, kvs map[Key]*item.Relation) error {

	panic("implement me")
}

func (r *rpcV1) Del(ctx context.Context, keys []Key) error {

	panic("implement me")
}

func buildFeatureRequest(reqCtx *Context, titles []*item.Title) *search_feature_thrift.SearchFeatureRequest {
	queryInfo := buildQueryInfo(reqCtx)
	docs := make([]*rescoreThrift.Doc, 0, len(titles))

	for _, title := range titles {
		var parentID int64 = 0
		docType := title.ContentDoc.DocType
		if docType == content.DocType_Answer {
			parentID = title.QuestionID
		}

		strParentID := strconv.FormatInt(parentID, 10)

		if title.IsDynamic == 0 {
			docs = append(docs, &rescoreThrift.Doc{
				ID:           strconv.FormatInt(title.ContentDoc.Id, 10),
				DocType:      DocType2Enum(docType),
				ParentID:     &strParentID,
				IsMultiTitle: false,
			})
		} else {
			docs = append(docs, &rescoreThrift.Doc{
				ID:             strconv.FormatInt(title.ContentDoc.Id, 10),
				DocType:        DocType2Enum(docType),
				ParentID:       &strParentID,
				IsMultiTitle:   true,
				RawTitle:       title.Title,
				BertCompVector: title.BertEmbedding,
				TermWordsBytes: title.Segment,
			})
		}
	}

	return &search_feature_thrift.SearchFeatureRequest{
		Query:        queryInfo,
		Docs:         docs,
		FeatureTypes: []rescoreThrift.FeatureType{rescoreThrift.FeatureType_RELEVANCE_DNN},
		Caller:       RelevanceFeatureName,
	}
}

func (r *rpcV1) getFeatureSet(ctx context.Context, req *search_feature_thrift.SearchFeatureRequest) (*feature.FeatureSet, error) {
	res, err := r.featureCli.ExtractFeature(ctx, req)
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

func buildQueryInfo(c *Context) *search_qu_thrift.QueryInfo {
	queryProfile := c.QueryProfile

	queryInfo := &search_qu_thrift.QueryInfo{
		RawQuery:     queryProfile.RawQuery,
		MemberID:     typeconv.ToPointer(c.MemberID),
		Platform:     c.Platform.String(),
		SearchHashID: c.ZaRequestID,
		NormedQuery:  queryProfile.NormalizedQuery,
		InputQuery:   c.Query,
	}

	embInfo := queryProfile.EmbeddingInfo
	if embInfo != nil && embInfo.CompressTitleBert != nil && embInfo.ContentBert_64D != nil && embInfo.Bert_32D != nil {
		queryInfo.CompressTitleBert = &search_qu_thrift.Embedding{
			Vector: embInfo.CompressTitleBert.Vector,
			Size:   embInfo.CompressTitleBert.Size,
		}
		queryInfo.ContentBert_64d = &search_qu_thrift.Embedding{
			Vector: embInfo.ContentBert_64D.Vector,
			Size:   embInfo.ContentBert_64D.Size,
		}
		queryInfo.Bert_32d = embInfo.Bert_32D.Vector
	}
	if queryProfile.CategoryInfo != nil && len(queryProfile.CategoryInfo.CategoryL1V6) > 0 {
		categoryL1V6 := queryProfile.CategoryInfo.CategoryL1V6[0]
		queryInfo.CategoryL1V6ID = int32(categoryL1V6.Id)
		queryInfo.CategoryL1V6Name = categoryL1V6.Name
		queryInfo.CategoryL1V6Score = categoryL1V6.Score
	}
	if queryProfile.CategoryInfo != nil && len(queryProfile.CategoryInfo.CategoryL2V6) > 0 {
		categoryL2V6 := queryProfile.CategoryInfo.CategoryL2V6[0]
		queryInfo.CategoryL2V6ID = int32(categoryL2V6.Id)
		queryInfo.CategoryL2V6Name = categoryL2V6.Name
		queryInfo.CategoryL2V6Score = categoryL2V6.Score
	}
	for _, intent := range queryProfile.IntentInfo {
		if intent.IntentField == query_profile.IntentField_CONSUMPTION_3C {
			queryInfo.IntentDegree = &intent.Prob
		}
	}
	if len(queryProfile.MainTerms) > 0 {
		terms := make([]*search_qu_thrift.QueryTerm, 0)
		termsCount := int32(0)
		for _, term := range queryProfile.MainTerms {
			queryTerm := &search_qu_thrift.QueryTerm{
				Term:           term.Text,
				OriginalTerm:   term.Text,
				IsStopword:     term.SegmentWord.IsStopWord,
				SynonymWeight:  term.SynonymWeight,
				Idf:            term.Idf,
				OriginalIdf:    term.Idf,
				SegmentWeight:  term.SegmentWeight,
				RecallWeight:   term.RecallWeight,
				IsMust:         term.IsMust,
				BeginIdx:       &term.SegmentWord.PositionBegin,
				Len:            &term.SegmentWord.Length,
				TermImportance: typeconv.ToPointer(term.TermImportance),
				Pos:            term.SegmentWord.PosType.String(),
			}
			if term.SegmentWord.GrainType == content.GrainType_Coarse {
				termsCount++
			}
			if proximity, ok := queryProfile.ProximityDict[term.Text]; ok {
				queryTerm.Pmi = math.Max(proximity.TitlePmi, proximity.QueryPmi)
				queryTerm.SideEntropy = math.Min(proximity.LeftEntropy, proximity.RightEntropy)
			}
			terms = append(terms, queryTerm)
			for _, expandTerm := range term.ExpandTerms {
				queryTerm := &search_qu_thrift.QueryTerm{
					Term:           expandTerm.Text,
					OriginalTerm:   term.Text,
					IsStopword:     term.SegmentWord.IsStopWord,
					SynonymWeight:  expandTerm.SynonymWeight,
					Idf:            expandTerm.Idf,
					OriginalIdf:    term.Idf,
					SegmentWeight:  0,
					RecallWeight:   term.RecallWeight,
					IsMust:         term.IsMust,
					BeginIdx:       &term.SegmentWord.PositionBegin,
					Len:            &term.SegmentWord.Length,
					TermImportance: typeconv.ToPointer(term.TermImportance),
					Pos:            term.SegmentWord.PosType.String(),
				}
				if proximity, ok := queryProfile.ProximityDict[expandTerm.Text]; ok {
					queryTerm.Pmi = math.Max(proximity.TitlePmi, proximity.QueryPmi)
					queryTerm.SideEntropy = math.Min(proximity.LeftEntropy, proximity.RightEntropy)
				}
				terms = append(terms, queryTerm)
			}
		}
		queryInfo.QueryTerms = terms
		queryInfo.TermsCount = typeconv.ToPointer(termsCount)
	}
	if queryProfile.RecencyInfo != nil {
		queryInfo.QueryRecencyScore = queryProfile.RecencyInfo.QueryRecencyScore
		queryInfo.LongDiffBigram = queryProfile.RecencyInfo.LongDiffBigram
		queryInfo.LongDiff = queryProfile.RecencyInfo.LongDiff
		queryInfo.RegencyDiff7 = queryProfile.RecencyInfo.RecencyDiff7
		queryInfo.RegencyDiff7Bigram = queryProfile.RecencyInfo.RecencyDiff7Bigram
		queryInfo.RegencyDiff14 = queryProfile.RecencyInfo.RecencyDiff14
		queryInfo.RegencyDiff14Bigram = queryProfile.RecencyInfo.RecencyDiff14Bigram
		queryInfo.Timeliness = queryProfile.RecencyInfo.Timeliness
	}
	if queryProfile.CtrInfo != nil {
		queryInfo.QueryCtr = queryProfile.CtrInfo.Ctr
		queryInfo.QueryPv = float64(queryProfile.CtrInfo.Pv)
	}
	return queryInfo
}

func (r *rpcV1) checkFeatureSet(fs *feature.FeatureSet, titles []*item.Title) (bool, string) {
	if fs == nil {
		return false, "fs_nil"
	}
	if len(fs.CandidateContent) != len(titles) {
		return false, "len_not_equal"
	}
	for _, value := range fs.CandidateContent {
		result, reason := checkCommonFeature(value)
		if !result {

			return false, reason
		}
	}

	return true, "true"
}

func checkCommonFeature(value *feature.ContentInfo) (bool, string) {
	if value.SearchDocInfo == nil {
		return false, "value.SearchDocInfo_nil"
	}
	if value.SearchDocInfo.QueryDocPairInfo == nil {
		return false, "value.SearchDocInfo.QueryDocPairInfo_nil"
	}
	if value.SearchDocInfo.QueryDocPairInfo.QueryTitleMatchData == nil {
		return false, "value.SearchDocInfo.QueryDocPairInfo.QueryTitleMatchData_nil"
	}

	bm25Title := value.SearchDocInfo.QueryDocPairInfo.QueryTitleMatchData.Bm25Title
	if math.IsNaN(float64(bm25Title)) {

		return false, "math.IsNaN(float64(bm25Title))"
	}

	coveredTitleRatio := value.SearchDocInfo.QueryDocPairInfo.QueryTitleMatchData.CoveredTitleRatio
	if math.IsNaN(float64(coveredTitleRatio)) {

		return false, "math.IsNaN(float64(coveredTitleRatio))"
	}

	if value.SearchDocInfo.QueryDocPairInfo.QueryContentMatchData == nil {
		return false, "value.SearchDocInfo.QueryDocPairInfo.QueryContentMatchData_nil"
	}
	if value.SearchDocInfo.QueryDocPairInfo.QueryDocBertSim == nil {
		return false, "value.SearchDocInfo.QueryDocPairInfo.QueryDocBertSim_nil"
	}
	bertRel := value.SearchDocInfo.QueryDocPairInfo.QueryDocBertSim.BertRel
	if math.IsNaN(float64(bertRel)) || bertRel == 0 {
		return false, "math.IsNaN(float64(bertRel))||bertRel==0"
	}
	return true, "true"
}

func replaceBrackets(s string) string {
	if len(s) == 0 {
		return "unknown"
	}
	s = strings.ReplaceAll(s, "(", "_")
	s = strings.ReplaceAll(s, ")", "_")
	s = strings.ReplaceAll(s, ",", "_")
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, "|", "_")
	return s
}

//nolint:mnd
func DocType2Enum(docType content.DocType_Type) int32 {
	switch docType {
	case content.DocType_Answer:
		return 5
	case content.DocType_Article:
		return 4
	case content.DocType_Question:
		return 7
	case content.DocType_Topic:
		return 10
	case content.DocType_Member:
		return 1
	case content.DocType_ZVideo:
		return 36
	case content.DocType_Pin:
		return 22
	default:

		return 0
	}
}

//nolint:misspell
const (
	StatsdRelateGauge     string = "zplus_engine.search.relate_guage.%s.%s"
	StatsdRelateCount     string = "zplus_engine.search.relate_count.%s.%s.count"
	StatsdRelateEachCount string = "zplus_engine.search.relate_each_count.%s.%s"
)

const (
	RelevanceModuleName   = "qt_relevance"
	RelevanceModuleNameV2 = "qc_relevance_v2"
)

const (
	RelevanceFeatureName   = "ad-zhiplus_relevance"
	RelevanceFeatureNameV2 = "zplus-relevance"
)
