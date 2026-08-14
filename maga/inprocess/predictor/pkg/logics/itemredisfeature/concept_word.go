package itemredisfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	ai "git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"
)

type ConceptWord struct {
	*model.FrameMappingLogic
	service ai.TagServiceClient
}

func NewConceptWord(name string, config map[string]string, service ai.TagServiceClient) *ConceptWord {
	l := &ConceptWord{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		service:           service,
	}
	l.MappingFunc = l.getConceptWord
	return l
}

func (m *ConceptWord) getConceptWord(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	return nil
}
