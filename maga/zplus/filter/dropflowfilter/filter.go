package dropflowfilter

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type FlowFilter struct {
	*filter.TelemetryFilter

	ImpRateKV     db.KV[string, float64]
	DropFlowRatio float64
}

func NewFlowFilter(name string, config map[string]string, dropFlowRatio float64, impRateKV db.KV[string, float64]) *FlowFilter {
	f := &FlowFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		ImpRateKV:       impRateKV,
		DropFlowRatio:   dropFlowRatio,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *FlowFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *FlowFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	query := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.Query
	impRate, err := f.ImpRateKV.Get(ctx, query)
	if err != nil {
		log.Errorf(ctx, "[DropFlowFilterErr] get imp rate by query err: %+v", err)
		return items, nil
	}

	if impRate > 0 && impRate < f.DropFlowRatio {
		return []*model.FrameItem{}, nil
	}
	return items, nil
}
