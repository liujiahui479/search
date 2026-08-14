package similar

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativeembeddingdb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"github.com/chenyanchen/db"
)

// @TYPE: feature
type FillSimilarLogic struct {
	*mapping.Paginator

	CreativeEmbeddingKV db.KV[creativeembeddingdb.Key, []float32] `inject:"creativeEmbeddingKV"`
}

func (f *FillSimilarLogic) InitLogic(name string, config map[string]string) (any, error) {
	f.Paginator = mapping.NewPaginator(name, config)
	f.Func = f.fill
	return f, nil
}

func (f *FillSimilarLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	contentEmbedding := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContentEmbedding
	if contentEmbedding == nil {
		return items, nil
	}
	var docType string
	switch {
	case plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextQuestionID != 0:
		docType = "question"
	case plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextArticleID != 0:
		docType = "article"
	default:
		return items, nil
	}

	for _, item := range items {
		title := plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Title.Value
		if title == "" {
			continue
		}

		ebVal, _ := f.CreativeEmbeddingKV.Get(ctx, creativeembeddingdb.Key{DocType: docType, Title: title})
		if len(ebVal) == 0 {
			continue
		}

		plutusModel.SetSimilarScore(ctx, item, Cosine(ebVal, contentEmbedding))
	}
	return items, nil
}
