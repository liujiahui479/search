package ab

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Holdout struct {
	*model.FrameABPreparerLogic
}

func NewHoldout(name string, config map[string]string) *Holdout {
	return &Holdout{
		FrameABPreparerLogic: model.NewFrameABPreparerLogic(name, config),
	}
}

func (hd *Holdout) InitLogic(name string, config map[string]string) (any, error) {
	hd.FrameABPreparerLogic = model.NewFrameABPreparerLogic(name, config)
	return hd, nil
}
