package empty

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Empty struct {
	*model.FrameMappingLogic
}

func NewEmpty(name string, config map[string]string) *Empty {
	l := &Empty{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping
	return l
}

func (m *Empty) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}
