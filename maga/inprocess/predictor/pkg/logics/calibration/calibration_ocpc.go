package calibration

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type CalibrationOCPC struct {
	*model.FrameMappingLogic
}

func NewCalibrationOCPC(name string, config map[string]string) *CalibrationOCPC {
	l := &CalibrationOCPC{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Process
	return l
}

func (m *CalibrationOCPC) Process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}
