package relationscore

import (
	"context"
	"fmt"
	"math"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type CosineRelationScoreLogic struct {
	*mapping.Paginator
}

func NewCosineRelationScoreLogic(name string, config map[string]string) *CosineRelationScoreLogic {
	res := &CosineRelationScoreLogic{
		Paginator: mapping.NewPaginator(name, config),
	}
	res.Func = res.handle
	return res
}

func (r *CosineRelationScoreLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.handle
	return r, nil
}

func (r *CosineRelationScoreLogic) handle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	expFlagValue := requestCtx.GetCommonContext().AbMap()["ve_a_relation"]
	queryEmb := r.getQueryEmb(requestCtx)
	minimumTitleCount := 1
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if len(bizItem.Titles) <= minimumTitleCount {
			continue
		}

		for _, title := range bizItem.Titles {
			score, err := r.calRelationScore(title.ID, title.BertEmbedding, queryEmb)
			if err != nil {
				log.Errorf(ctx, "[calCosineRelationScoreErr] err: %+v", err)
				continue
			}
			title.Relation.CosineRelationScore = score
			if expFlagValue == "1" || expFlagValue == "2" {
				title.Relation.RelationScore = score
				title.Relation.RelPredicted = true
			}
		}
	}
	return items, nil
}

func (r *CosineRelationScoreLogic) getQueryEmb(requestCtx *model.FrameRequestContext) []float64 {
	bizCtx := zplusContext.ZplusContext3(requestCtx)
	if bizCtx.Features.QueryInfo == nil || bizCtx.Features.QueryInfo.QueryProfile == nil {
		return nil
	}

	return bizCtx.Features.QueryInfo.QueryProfile.GetEmbeddingInfo().GetCompressTitleBert().GetVector()
}

func (r *CosineRelationScoreLogic) calRelationScore(titleId string, vectorA, vectorB []float64) (float64, error) {
	if len(vectorA) != len(vectorB) {
		return 0, fmt.Errorf("%v vectora length %v not equal vectorb %v", titleId, len(vectorA), len(vectorB))
	}

	var dotProduct float64
	var normA, normB float64
	for i := range vectorA {
		dotProduct += vectorA[i] * vectorB[i]
		normA += vectorA[i] * vectorA[i]
		normB += vectorB[i] * vectorB[i]
	}

	if normA == 0 || normB == 0 {
		return 0, fmt.Errorf("zero vector")
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}
