package bidfilter

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	cond "git.in.zhihu.com/ad-engine/tower/maga/zplus/filter/condition"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const minBidPrice = 35

func NewMinPriceFilterForSearch(name string, config map[string]string) *MinPriceFilter {

	checker := cond.And(

		cond.Not(cond.And(
			cond.NewZoneChecker(zone.AdZoneZoca),
			cond.NewTrafficSourceChecker(promotion.TrafficSourceOutSite),
		)),

		cond.NewCostTypeChecker(promotion.CostTypeCPC),

		cond.NewIntelligentExpansionChecker(),
	)

	return NewMinPriceFilter(name, config, checker, minBidPrice)
}
