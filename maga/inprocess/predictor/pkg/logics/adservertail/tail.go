package adservertail

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type TailMapper struct {
	*model.FrameMappingLogic
}

func NewTailMapper(name string, config map[string]string) *TailMapper {
	l := &TailMapper{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Mapping

	l.SetNeedSignal(true)
	return l
}

func (m *TailMapper) Mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}
