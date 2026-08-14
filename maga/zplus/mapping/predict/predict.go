package predict

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/query"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	fieldPrerankRel      = "prerank_rel"
	fieldPrerankCTR      = "prerank_ctr"
	fieldPrerankCVR      = "prerank_cvr"
	fieldPrerankOrderCVR = "prerank_order_cvr"
	fieldPrerankDeepCVR  = "prerank_deep_cvr"
	fieldPrerankOcpxCTR  = "prerank_ocpx_ctr"
	fieldPrerankOcpxCVR  = "prerank_ocpx_cvr"
	fieldCTR             = "ctr"
	fieldCVR             = "cvr"
	fieldOrderCVR        = "order_cvr"
	fieldDeepCVR         = "deep_cvr"
	fieldOcpxCTR         = "ocpx_ctr"
	fieldOcpxCVR         = "ocpx_cvr"
	filedVoteUp          = "voteUp"
	filedCollect         = "collect"
	filedShare           = "share"
	filedComment         = "comment"
	filedThank           = "thank"
	filedFollowAuthor    = "followAuthor"
	filedValidRead       = "valid_read"
	filedPosInteraction  = "pos_interaction"
	filedClueDeepCvr     = "clue_cvr"
)

type PredictLogic struct {
	*mapping.Paginator

	Client serving.PredictServiceClient `inject:"predictService"`
	Model  string                       `inject:"modelName"`

	MappingFeild map[string]string `inject:"map"`
}

func NewPredictLogic(
	name string,
	config map[string]string,
	client serving.PredictServiceClient,
	modelName string,
	_mapping map[string]string,
) *PredictLogic {
	logic := &PredictLogic{
		Paginator: mapping.NewPaginator(name, config),

		Client: client,
		Model:  modelName,

		MappingFeild: _mapping,
	}

	logic.BizNodeType = "predict"
	logic.Func = logic.bizMapping

	return logic
}

func (p *PredictLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.BizNodeType = "predict"
	p.Func = p.bizMapping
	return p, nil
}

func (p *PredictLogic) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	featureSet := buildFeatureSet(requestCtx, user, items)

	req := &serving.PredictRequest{ModelName: p.Model, Request: featureSet}
	resp, err := p.Client.PredictModel(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("predict: %w", err)
	}

	if len(resp.Result) != len(items) {
		log.Errorf(ctx, "predict: result count not match, expect %d, got %d", len(items), len(resp.Result))
		return items, nil
	}

	p.handlePredictedResult(items, resp)

	return items, nil
}

func buildFeatureSet(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) *feature.FeatureSet {
	bizContext := zplusContext.ZplusContext3(requestCtx)

	itemFeatures := buildItemFeatures(items)

	var queryInfo *query.QueryInfo

	if bizContext.Features.QueryInfo.UnmarshalQueryInfoSuccess && bizContext.Features.QueryInfo.QueryProfile != nil {
		queryInfo = &query.QueryInfo{QueryProfile: bizContext.Features.QueryInfo.QueryProfile}
	}

	return &feature.FeatureSet{
		User:             zplusUser.ZplusUser2(user.GetBizUser().Pandora).Features.UserInfo,
		Context:          bizContext.Features.ReqFeature,
		RequestContent:   bizContext.Features.ReqContent,
		CandidateContent: itemFeatures,
		Query:            queryInfo,
	}
}

func buildItemFeatures(items []*model.FrameItem) []*feature.ContentInfo {
	features := make([]*feature.ContentInfo, 0, len(items))
	for _, item := range items {
		features = append(features, zplusItem.ZplusItem3(item).GetContent().GetFeatureInfo().GetContentInfo())
	}
	return features
}

func (p *PredictLogic) handlePredictedResult(items []*model.FrameItem, resp *serving.PredictResponse) {
	results := resp.GetResult()

	for idx, item := range items {
		scores := results[idx].GetTaskScore()
		bizItem := zplusItem.ZplusItem3(item)

		for k, v := range p.MappingFeild {
			score := scores[v]
			switch k {
			case fieldCTR:
				bizItem.Prediction.Ctr = score

				bizItem.Prediction.ModelName = resp.GetModelName()
				bizItem.Prediction.ModelVersion = resp.GetModelVersion()
			case fieldCVR:
				bizItem.Prediction.Cvr = score
			case fieldOrderCVR:
				bizItem.Prediction.OrderCvr = score
			case fieldDeepCVR:
				bizItem.Prediction.DeepCvr = score
			case fieldOcpxCTR:
				bizItem.Prediction.OcpxCtr = score
			case fieldOcpxCVR:
				bizItem.Prediction.OcpxCvr = score
			case filedVoteUp:
				bizItem.Prediction.VoteUp = score
			case filedCollect:
				bizItem.Prediction.Collect = score
			case filedShare:
				bizItem.Prediction.Share = score
			case filedComment:
				bizItem.Prediction.Comment = score
			case filedThank:
				bizItem.Prediction.Thank = score
			case filedFollowAuthor:
				bizItem.Prediction.Followee = score
			case filedValidRead:
				bizItem.Prediction.ValidRead = score
			case filedPosInteraction:
				bizItem.Prediction.PosInteraction = score
			case filedClueDeepCvr:
				bizItem.Prediction.ClueDeepCvr = score
			}

			if score == 0 {
				statsd.Increment(strings.Join([]string{"zplus_engine.predict.zero_score", k}, "."))
			}
		}
	}
}
