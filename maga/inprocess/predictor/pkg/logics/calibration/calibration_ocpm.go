package calibration

import (
	"context"
	"math"

	"git.in.zhihu.com/ad-engine/tower/maga/model"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type CalibrationOCPM struct {
	*model.FrameMappingLogic
}

func NewCalibrationOCPM(name string, config map[string]string) *CalibrationOCPM {
	l := &CalibrationOCPM{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
	}
	l.MappingFunc = l.Process
	return l
}

func getPcoc(ctx context.Context, item *model.FrameItem) (float32, string) {
	adPCOC, ok := item.GetFloat32(ctx, util.AdPCOC)
	if ok && adPCOC > 0 {
		return adPCOC, "ad"
	}
	custPCOC, ok := item.GetFloat32(ctx, util.CustPCOC)
	if ok && custPCOC > 0 {
		return adPCOC, "cust"
	}
	zonePCOC, ok := item.GetFloat32(ctx, util.ZonePCOC)
	if ok && custPCOC > 0 {
		return zonePCOC, "zone"
	}
	return 1, "none"
}

func (m *CalibrationOCPM) Process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		pcoc, _ := getPcoc(ctx, item)
		decay := float32(0.9)
		boost := float32(1.0) / pcoc
		boost = 1 + (boost-1)*decay
		boost = float32(math.Max(math.Min(float64(boost), 2), 0.5))
		item.SetFloat64(ctx, util.RankConvRate, util.GetModelConvRate(ctx, item)*float64(boost))
	}
	return nil
}
