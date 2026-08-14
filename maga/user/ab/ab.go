package ab

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: filter
type AB struct {
	*model.FrameABPreparerLogic
}

func NewAB(name string, config map[string]string) *AB {
	return &AB{
		FrameABPreparerLogic: model.NewFrameABPreparerLogic(name, config),
	}
}

func (ab *AB) InitLogic(name string, config map[string]string) (any, error) {
	ab.FrameABPreparerLogic = model.NewFrameABPreparerLogic(name, config)
	return ab, nil
}
