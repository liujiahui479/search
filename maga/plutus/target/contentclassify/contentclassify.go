package contentclassify

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
)

// @TYPE: feature
type ContentClassify struct {
	*target.Logger
	ContentFeatureKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile] `inject:"content_feature_kv"`
	Classify         string                                                   `inject:"content_classify"`
}

func (c *ContentClassify) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.classify
	return c, nil
}

func (c *ContentClassify) classify(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	if zone.IsNuwaFamily(requestCtx.GetBizContext().ZoneID) {
		return nil
	}
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	key := model.FrameUniqueID{}
	if pandoraCtx.ContextAnswerID > 0 {
		key.Id = pandoraCtx.ContextAnswerID
		key.DocType = content.DocType_Answer
	} else if pandoraCtx.ContextArticleID > 0 {
		key.Id = pandoraCtx.ContextArticleID
		key.DocType = content.DocType_Article
	} else {
		return nil
	}
	result, _ := c.ContentFeatureKV.Get(ctx, []model.FrameUniqueID{key})
	if len(result) == 0 || result[key] == nil {
		return nil
	}
	c.setContentClassify(requestCtx, result[key])
	return nil
}

func (c *ContentClassify) setContentClassify(requestCtx *model.FrameRequestContext, objectProfile *tag_core.ObjectProfile) {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	val, ok := objectProfile.GetTags()[c.Classify]
	if !ok || len(val.GetTagItems()) == 0 || len(val.GetTagItems()[0].GetTagValueInfos()) == 0 {
		return
	}
	tag := val.GetTagItems()[0].GetTagValueInfos()[0].GetTagValue()
	switch tag {
	case "education_content":
		pandoraCtx.ContentIsEducation = true
	case "盐选", "会员", "会员小说":
		pandoraCtx.ContentIsPaid = true
	}
}
