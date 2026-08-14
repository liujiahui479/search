package fetch

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"

	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type QueryFeature struct {
	*model.FrameUserLogic
}

func NewQueryFeature(name string, config map[string]string) *QueryFeature {
	l := &QueryFeature{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
	}
	l.UserFunc = l.getQueryFeature
	return l
}

func (m *QueryFeature) getQueryFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	query, _ := requestCtx.DataMap().GetString(ctx, util.Query)
	queryTerms, _ := requestCtx.DataMap().GetList(ctx, util.QueryTerms)
	queryEmb64d, _ := requestCtx.DataMap().GetList(ctx, util.QueryEmb64d)
	queryEmb128d, _ := requestCtx.DataMap().GetList(ctx, util.QueryEmb128d)
	var terms []string
	queryTermsV2, ok := queryTerms.([]string)
	if ok {
		terms = queryTermsV2
	}
	var emb64d *common.Vector
	var emb128d *common.Vector
	queryEmb64d2, ok := queryEmb64d.([]float32)
	if ok {
		emb64d = &common.Vector{
			Values: queryEmb64d2,
		}
	}

	queryEmb128d2, ok := queryEmb128d.([]float32)
	if ok {
		emb128d = &common.Vector{
			Values: queryEmb128d2,
		}
	}

	userD, _ := user.DataMap().GetMap(ctx, plutusModel.Feature)
	userInfo, _ := userD.(*feature.UserInfo)
	userInfo.Query = &feature.Query{
		Query:            query,
		QueryTerms:       terms,
		EmbeddingDim_64:  emb64d,
		EmbeddingDim_128: emb128d,
	}
	return nil
}
