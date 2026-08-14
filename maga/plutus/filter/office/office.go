package office

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

const (
	officeOnlyNonLimit  = 0
	officeOnlyCommon    = 1
	officeOnlyExclusive = 2
)

type OfficeFilter struct {
	*filter.TelemetryFilter
}

func NewOfficeFilter(name string, config map[string]string) *OfficeFilter {
	f := &OfficeFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (o *OfficeFilter) InitLogic(name string, config map[string]string) (any, error) {
	o.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	o.TelemetryFilterFunc = o.Filter
	return o, nil
}

func (o *OfficeFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	userIP := requestCtx.GetBizContext().UserIP
	xTrafficSource := requestCtx.GetBizContext().Headers["x-traffic-source"]
	if IsDebugIP(userIP) || IsOfficeNetwork(xTrafficSource) {
		return o.getAdsOnOfficeEnv(ctx, items), nil
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusModel.GetIndexAd(ctx, item).GetOfficeOnly() == officeOnlyNonLimit {
			results = append(results, item)
		}
	}
	return results, nil
}

func (o *OfficeFilter) getAdsOnOfficeEnv(ctx context.Context, items []*model.FrameItem) []*model.FrameItem {

	exclusiveOfficeMap := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {

		if plutusModel.GetIndexAd(ctx, item).GetOfficeOnly() == officeOnlyExclusive && plutusModel.GetCreativeInfo(ctx, item) != nil {
			exclusiveOfficeMap = append(exclusiveOfficeMap, item)
		}
	}

	if len(exclusiveOfficeMap) > 0 {
		return exclusiveOfficeMap
	}

	return items
}
