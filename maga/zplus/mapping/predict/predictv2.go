package predict

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	featurepb "git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	aicontent "git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

const (
	defaultPagingPredictType = int32(serving.PredictType_PRE_RANK_PLUS)

	fieldNegFeedback    = "neg_feedback"
	fieldFinish         = "finish"
	fieldPosInteraction = "pos_interaction"
	fieldPrerankClueDvr = "prerank_clue_dvr"
)

type PagingPredictV2Logic struct {
	*mapping.Paginator

	Client serving.PredictServiceClient `inject:"predictService"`
	Model  string                       `inject:"modelName"`

	MappingFeild map[string]string `inject:"map"`

	pageSize    int
	predictType serving.PredictType
}

type uniqueContentGroup struct {
	docID model.FrameUniqueID
	items []*model.FrameItem
}

func (p *PagingPredictV2Logic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.BizNodeType = "predict"
	p.Func = p.bizMapping
	p.parseConfig(config)
	return p, nil
}

func (p *PagingPredictV2Logic) bizMapping(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	fn := func(pageItems []*model.FrameItem) []*model.FrameItem {
		groups := p.groupUniqueContentItems(pageItems)
		if err := p.predictPage(ctx, user, groups); err != nil {
			log.Errorf(ctx, "paging predict failed, model=%s err=%v", p.Model, err)
		}
		return pageItems
	}

	pageSize := config.GetIntByNamespace("application", "predict_page_size", PAGE_SIZE)
	if p.pageSize > 0 {
		pageSize = p.pageSize
	}
	slices.PaginateWithRet(items, pageSize, fn)

	return items, nil
}

func (p *PagingPredictV2Logic) parseConfig(config map[string]string) {
	p.pageSize = 0
	if value, err := strconv.Atoi(config["pageSize"]); err == nil && value > 0 {
		p.pageSize = value
	}

	p.predictType = serving.PredictType(defaultPagingPredictType)
	if value, err := strconv.ParseInt(config["predictType"], 10, 32); err == nil {
		p.predictType = serving.PredictType(value)
	}
}

func (p *PagingPredictV2Logic) groupUniqueContentItems(items []*model.FrameItem) []*uniqueContentGroup {
	groups := make([]*uniqueContentGroup, 0, len(items))
	indexByDocID := make(map[model.FrameUniqueID]int, len(items))
	for _, item := range items {
		docID := zplusItem.ZplusItem3(item).DocID
		if idx, ok := indexByDocID[docID]; ok {
			groups[idx].items = append(groups[idx].items, item)
			continue
		}
		indexByDocID[docID] = len(groups)
		groups = append(groups, &uniqueContentGroup{
			docID: docID,
			items: []*model.FrameItem{item},
		})
	}
	return groups
}

func (p *PagingPredictV2Logic) predictPage(ctx context.Context, user *model.FrameUser, groups []*uniqueContentGroup) error {
	req, err := p.constructRequest(user, groups)
	if err != nil {
		return err
	}

	resp, err := p.Client.PredictModel(ctx, req)
	if err != nil {
		return fmt.Errorf("predict model: %w", err)
	}
	p.handleVectorPredictedResult(groups, resp)
	return nil
}

func (p *PagingPredictV2Logic) constructRequest(user *model.FrameUser, groups []*uniqueContentGroup) (*serving.PredictRequest, error) {
	req := &serving.PredictRequest{
		ModelName:             p.Model,
		PredictType:           p.predictType,
		ReturnTaskScoreVector: true,
		SkipResultId:          true,
		Request: &featurepb.FeatureSet{
			CandidateContent: p.buildCandidateContents(groups),
		},
	}

	bizUser := zplusUser.ZplusUser3(user)
	if p.hasUserEmbedding(bizUser) {
		req.UserEmbedding = bizUser.Features.SearchEmbedding
		return req, nil
	}

	featureSetBytes, err := p.getFeatureSetBytes(bizUser)
	if err != nil {
		return nil, err
	}
	req.FeatureSetBytes = featureSetBytes
	return req, nil
}

func (p *PagingPredictV2Logic) buildCandidateContents(groups []*uniqueContentGroup) []*featurepb.ContentInfo {
	contents := make([]*featurepb.ContentInfo, 0, len(groups))
	for _, group := range groups {
		contents = append(contents, &featurepb.ContentInfo{
			Ai: &aicontent.ContentProfile{
				DocIdentity: &aicontent.DocIdentity{
					Id:      group.docID.Id,
					DocType: group.docID.DocType,
				},
			},
		})
	}
	return contents
}

func (p *PagingPredictV2Logic) hasUserEmbedding(bizUser *zplusUser.User) bool {
	return bizUser != nil &&
		bizUser.Features != nil &&
		bizUser.Features.SearchEmbedding != nil &&
		len(bizUser.Features.SearchEmbedding.GetValue()) > 0
}

func (p *PagingPredictV2Logic) getFeatureSetBytes(bizUser *zplusUser.User) ([]byte, error) {
	if bizUser == nil || bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		return nil, nil
	}
	return proto.Marshal(&featurepb.FeatureSet{User: bizUser.Features.UserInfo})
}

func (p *PagingPredictV2Logic) handleVectorPredictedResult(groups []*uniqueContentGroup, resp *serving.PredictResponse) {
	taskScoreMap := resp.GetTaskScore()
	if len(taskScoreMap) == 0 {
		log.Errorf(context.Background(), "paging predict: task_score empty, model=%s", p.Model)
		return
	}

	fieldVectors := make(map[string][]float64, len(p.MappingFeild))
	for field, target := range p.MappingFeild {
		vector := p.getTaskScoreVector(taskScoreMap, target)
		if len(vector) != len(groups) {
			log.Errorf(context.Background(), "paging predict: vector length mismatch, model=%s field=%s expect=%d got=%d", p.Model, field, len(groups), len(vector))
			continue
		}
		fieldVectors[field] = vector
	}

	for idx, group := range groups {
		scoreMap := make(map[string]float64, len(fieldVectors))
		for field, vector := range fieldVectors {
			scoreMap[field] = vector[idx]
		}
		p.assignScores(group.items, scoreMap, resp)
	}
}

func (p *PagingPredictV2Logic) getTaskScoreVector(taskScoreMap map[string]*serving.PBVector, key string) []float64 {
	if vector, ok := taskScoreMap[key]; ok && vector != nil {
		return vector.GetValue()
	}
	return nil
}

func (p *PagingPredictV2Logic) assignScores(items []*model.FrameItem, scores map[string]float64, resp *serving.PredictResponse) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		for field, score := range scores {
			switch field {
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
			case fieldPrerankCTR:
				bizItem.Prediction.PrerankCtr = score
				bizItem.Prediction.PrerankModelName = resp.GetModelName()
				bizItem.Prediction.PrerankModelVersion = resp.GetModelVersion()
			case fieldPrerankCVR:
				bizItem.Prediction.PrerankCvr = score
			case fieldPrerankOrderCVR:
				bizItem.Prediction.PrerankOrderCvr = score
			case fieldPrerankDeepCVR:
				bizItem.Prediction.PrerankDeepCvr = score
			case fieldPrerankOcpxCTR:
				bizItem.Prediction.PrerankOcpxCtr = score
			case fieldPrerankOcpxCVR:
				bizItem.Prediction.PrerankOcpxCvr = score
			case fieldPrerankRel:
				bizItem.Prediction.PrerankRelScore = score
			case fieldPrerankClueDvr:
				bizItem.Prediction.PrerankClueDvr = score
			case fieldNegFeedback:
				bizItem.Prediction.NegFeedback = score
			case fieldFinish:
				bizItem.Prediction.PrerankFinish = score
			case fieldPosInteraction:
				bizItem.Prediction.PrerankInteraction = score
			}
			if score == 0 {
				statsd.Increment(strings.Join([]string{"zplus_engine.predict.zero_score", field}, "."))
				statsd.Increment(strings.Join([]string{"zplus_engine.predict.zero_score", p.Model, field}, "."))
			}
		}

		if multiTask := p.buildMultiTaskResult(scores); multiTask != nil {
			bizItem.GetRanking().MultiTaskResult = multiTask
		}
	}
}

func (p *PagingPredictV2Logic) buildMultiTaskResult(scores map[string]float64) *macro.MultiTaskPredictResult {
	_, hasCtr := scores[fieldCTR]
	_, hasCvr := scores[fieldCVR]
	_, hasNegFeedback := scores[fieldNegFeedback]
	orderCvr, hasOrderCvr := scores[fieldOrderCVR]
	if !hasCtr && !hasCvr && !hasNegFeedback && !hasOrderCvr {
		return nil
	}

	result := &macro.MultiTaskPredictResult{
		Ctr:         scores[fieldCTR],
		Cvr:         scores[fieldCVR],
		NegFeedback: scores[fieldNegFeedback],
		OrderCvr:    0,
	}
	if hasOrderCvr {
		result.OrderCvr = orderCvr
		result.DeepCvr = orderCvr
	}
	return result
}
