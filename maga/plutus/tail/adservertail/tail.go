package adservertail

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: feature
type TailMapper struct {
	*model.FrameMappingLogic
}

func NewTailMapper(name string, config map[string]string) *TailMapper {
	l := &TailMapper{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.bizMapping

	l.SetNeedSignal(true)
	return l
}

func (m *TailMapper) InitLogic(name string, config map[string]string) (any, error) {
	m.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	m.MappingFunc = m.bizMapping

	m.SetNeedSignal(true)
	return m, nil
}

func (m *TailMapper) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	defer m.doGF(ctx, requestCtx, user, items)
	return nil
}
