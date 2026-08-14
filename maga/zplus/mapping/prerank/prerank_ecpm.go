package prerank

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	businessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	defaultPrerankFactor = 1.0
)

// @TYPE: feature_builder
type PrerankEcpmLogic struct {
	CluePromotion           float64 `config:"cluePromotion"`
	GoalFactorByValidView   float64 `config:"goalFactorByValidView"`
	GoalFactorByInteractive float64 `config:"goalFactorByInteractive"`
}

func (l *PrerankEcpmLogic) Load(_ context.Context, _ string, _ map[string]string) error {
	if l.CluePromotion <= 0 {
		l.CluePromotion = defaultPrerankFactor
	}
	if l.GoalFactorByValidView <= 0 {
		l.GoalFactorByValidView = defaultPrerankFactor
	}
	if l.GoalFactorByInteractive <= 0 {
		l.GoalFactorByInteractive = defaultPrerankFactor
	}
	return nil
}

func (l *PrerankEcpmLogic) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, frameItem := range items {
		bizItem := zplusItem.ZplusItem3(frameItem)
		if bizItem == nil || bizItem.Promotion == nil || bizItem.Ranking == nil || bizItem.Bill == nil {
			continue
		}
		l.fillPrerankEcpm(zoneID, bizItem)
	}
	return nil
}

func (l *PrerankEcpmLogic) fillPrerankEcpm(zoneID int64, item *zplusItem.Item) {
	ranking := item.GetRanking()
	if ranking.AlgFactor == nil {
		ranking.AlgFactor = &zplusItem.AlgFactor{}
	}

	ctr := item.Prediction.PrerankCtr
	predictOcpxCvr := l.getPredictOcpxCvr(zoneID, item)
	preRankValue := l.getPreRankValue(zoneID, item, ctr, predictOcpxCvr)

	ranking.AlgFactor.AlgorithmWeight = defaultPrerankFactor
	ranking.AlgFactor.BudgetFactorValue = l.getBudgetFactor(ranking.AlgFactor)
	ranking.PrerankOcpxCvr = predictOcpxCvr
	ranking.PrerankEcpm = preRankValue
	ranking.PrerankOriginalECpm = l.getOriginalPreRankValue(zoneID, item, ctr, predictOcpxCvr)
	item.GetBill().PrerankBidPrice = l.getPredictBidPrice(zoneID, item, preRankValue, ctr)
}

func (l *PrerankEcpmLogic) getPredictOcpxCvr(zoneID int64, item *zplusItem.Item) float64 {
	ocpxGoal := item.GetPromotion().GetOcpxGoal(zoneID)

	cvr := item.Prediction.PrerankCvr
	switch ocpxGoal {
	case int64(businessAd.OcpxGoalEnum_VALID_VIEW):
		cvr = item.Prediction.PrerankFinish
	case int64(businessAd.OcpxGoalEnum_INTERACTIVE):
		cvr = item.Prediction.PrerankInteraction
	}

	ocpxCvr := 0.0
	if cvr > 0 {
		ocpxCvr = cvr
	}

	deepCvr := 0.0
	if item.Prediction.PrerankCvr > 0 {
		deepCvr = item.Prediction.PrerankDeepCvr
	}

	predictOcpxCvr := 0.0
	switch ocpxGoal {
	case int64(businessAd.OcpxGoalEnum_DEFAULT):
	case int64(businessAd.OcpxGoalEnum_PLUGIN_CLICK),
		int64(businessAd.OcpxGoalEnum_VALID_VIEW),
		int64(businessAd.OcpxGoalEnum_INTERACTIVE),
		int64(businessAd.OcpxGoalEnum_BUY):
		predictOcpxCvr = ocpxCvr
	default:
		predictOcpxCvr = deepCvr
	}

	if l.isTopstoryClueOcpcSecond(zoneID, item.GetPromotion()) {
		predictOcpxCvr = item.Prediction.PrerankClueDvr
	}
	return predictOcpxCvr
}

func (l *PrerankEcpmLogic) getPreRankValue(zoneID int64, item *zplusItem.Item, ctr, ocvr float64) float64 {
	pt := item.GetPromotion()
	aw := defaultPrerankFactor
	bf := l.getBudgetFactor(item.GetRanking().AlgFactor)
	bootFactor := l.getBootFactor(item.GetRanking().AlgFactor)
	ecpcFactor := l.getEcpcFactor(item.GetRanking().AlgFactor)
	weightedFactor := l.getWeightedFactor(item.GetRanking().AlgFactor)

	if !l.isOcpcSecondByZone(zoneID, pt) {
		return l.getCpcBidPrice(zoneID, pt) * ctr * aw * bootFactor * ecpcFactor * weightedFactor
	}

	goalFactor := l.getGoalFactor(zoneID, pt)
	if l.isTopstoryClueOcpcSecond(zoneID, pt) && ocvr <= 0 {
		return l.getCpcBidPrice(zoneID, pt) * ctr * aw * bootFactor * ecpcFactor * weightedFactor * goalFactor
	}

	preRankValue := l.getOcpxPrice(zoneID, pt) * bf * ctr * ocvr * aw * bootFactor * ecpcFactor * weightedFactor * goalFactor
	if l.isTopstoryClueOcpcSecond(zoneID, pt) && ocvr > 0 {
		preRankValue *= l.CluePromotion
	}
	return preRankValue
}

func (l *PrerankEcpmLogic) getOriginalPreRankValue(zoneID int64, item *zplusItem.Item, ctr, ocvr float64) float64 {
	pt := item.GetPromotion()
	if !l.isOcpcSecondByZone(zoneID, pt) {
		return l.getOriginalCpcBidPrice(zoneID, pt) * ctr
	}
	if l.isTopstoryClueOcpcSecond(zoneID, pt) && ocvr <= 0 {
		return l.getCpcBidPrice(zoneID, pt) * ctr
	}
	return l.getOcpxPrice(zoneID, pt) * ctr * ocvr
}

func (l *PrerankEcpmLogic) getPredictBidPrice(zoneID int64, item *zplusItem.Item, preRankValue, ctr float64) float64 {
	if ctr <= 0 {
		return 0
	}

	pt := item.GetPromotion()
	if l.getCostType(zoneID, pt) == promotion.CostTypeCPC || l.isOcpcFirstByZone(zoneID, pt) {
		return preRankValue / ctr
	}
	if l.isOcpcSecondByZone(zoneID, pt) {
		return preRankValue / (ctr * l.getGoalFactor(zoneID, pt))
	}
	return 0
}

func (l *PrerankEcpmLogic) getCostType(zoneID int64, pt *promotion.Promotion) int8 {
	return pt.GetCostTypeByZoneID(zoneID)
}

func (l *PrerankEcpmLogic) getGoalFactor(zoneID int64, pt *promotion.Promotion) float64 {
	switch pt.GetOcpxGoal(zoneID) {
	case int64(businessAd.OcpxGoalEnum_VALID_VIEW):
		return l.GoalFactorByValidView
	case int64(businessAd.OcpxGoalEnum_INTERACTIVE):
		return l.GoalFactorByInteractive
	default:
		return defaultPrerankFactor
	}
}

func (l *PrerankEcpmLogic) getBudgetFactor(factor *zplusItem.AlgFactor) float64 {
	if factor != nil && factor.OcpcBf > 0 {
		return factor.OcpcBf
	}
	return defaultPrerankFactor
}

func (l *PrerankEcpmLogic) getBootFactor(factor *zplusItem.AlgFactor) float64 {
	if factor != nil && factor.BootFactor > 0 {
		return factor.BootFactor
	}
	return defaultPrerankFactor
}

func (l *PrerankEcpmLogic) getEcpcFactor(factor *zplusItem.AlgFactor) float64 {
	if factor != nil && factor.Ecpc > 0 {
		return factor.Ecpc
	}
	return defaultPrerankFactor
}

func (l *PrerankEcpmLogic) getWeightedFactor(factor *zplusItem.AlgFactor) float64 {
	if factor != nil && factor.WeightCoef > 0 {
		return factor.WeightCoef
	}
	return defaultPrerankFactor
}

func (l *PrerankEcpmLogic) getCpcBidPrice(zoneID int64, pt *promotion.Promotion) float64 {
	return pt.GetCpcBidPriceByZoneID(zoneID)
}

func (l *PrerankEcpmLogic) getOriginalCpcBidPrice(zoneID int64, pt *promotion.Promotion) float64 {
	if zoneID == zone.AdZoneSearch && pt.AdSearchBidPrice > 0 {
		return pt.AdSearchBidPrice
	}
	if pt.AdBidPrice > 0 {
		return pt.AdBidPrice
	}
	return l.getCpcBidPrice(zoneID, pt)
}

func (l *PrerankEcpmLogic) getOcpxPrice(zoneID int64, pt *promotion.Promotion) float64 {
	if zoneID == zone.AdZoneSearch && pt.SearchOcpxPrice > 0 {
		return pt.SearchOcpxPrice
	}
	return pt.OcpxPrice
}

func (l *PrerankEcpmLogic) isTopstoryClueOcpcSecond(zoneID int64, pt *promotion.Promotion) bool {
	return zoneID == zone.AdZoneTopstory &&
		pt.GetOcpxGoal(zoneID) == int64(businessAd.OcpxGoalEnum_CLUE_COLLECTION) &&
		l.isOcpcSecondByZone(zoneID, pt)
}

func (l *PrerankEcpmLogic) isOcpcFirstByZone(zoneID int64, pt *promotion.Promotion) bool {
	if zoneID == zone.AdZoneSearch {
		return pt.SearchCostType == promotion.CostTypeOCPX && pt.SearchOcpxType == int64(promotion.OcpxTypeNONE)
	}
	return pt.IsOcpcFirst()
}

func (l *PrerankEcpmLogic) isOcpcSecondByZone(zoneID int64, pt *promotion.Promotion) bool {
	if zoneID == zone.AdZoneSearch {
		return pt.IsSearchOcpcSecond()
	}
	return pt.IsOcpcSecond()
}
