package realfill

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Logic struct {
	*model.FrameMappingLogic
}

func NewLogic(name string,
	config map[string]string,
) *Logic {
	logic := &Logic{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	logic.MappingFunc = logic.Do

	logic.SetNeedSignal(true)
	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	l.MappingFunc = l.Do
	l.SetNeedSignal(true)
	return l, nil
}

func (l *Logic) Do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}
