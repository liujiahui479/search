package bidfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter/condition"
	cond "git.in.zhihu.com/ad-engine/tower/maga/zplus/filter/condition"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type MinPriceFilter struct {
	*filter.TelemetryFilter

	checker condition.Checker

	Min float64 `option:"min"`
}

func NewMinPriceFilter(name string, config map[string]string, checker condition.Checker, min float64) *MinPriceFilter {

	if checker == nil {
		checker = condition.True()
	}
	f := &MinPriceFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		checker:         checker,
		Min:             min,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *MinPriceFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	f.checker = cond.And(

		cond.Not(cond.And(
			cond.NewZoneChecker(zone.AdZoneZoca),
			cond.NewTrafficSourceChecker(promotion.TrafficSourceOutSite),
		)),

		cond.NewCostTypeChecker(promotion.CostTypeCPC),

		cond.NewIntelligentExpansionChecker(),
	)
	return f, nil
}

func (f *MinPriceFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	zoneID := requestCtx.GetBizContext().ZoneID

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		if !f.checker.NeedFilter(requestCtx.GetBizContext(), user.GetBizUser(), item.GetBizItem()) {
			results = append(results, item)
			continue
		}

		promotion := bizItem.Promotion

		bidPrice := promotion.GetCpcBidPriceByZoneID(zoneID)

		if promotion.IsBoot && zoneID == zone.AdZoneTopstory && bizItem.GetRanking().AlgFactor.BootFactor > 0 {
			bidPrice = promotion.BidPrice * bizItem.GetRanking().AlgFactor.BootFactor
		}

		if bidPrice >= f.Min {
			results = append(results, item)
			continue
		}

	}

	return results, nil
}
