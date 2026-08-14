package bf

import (
	"context"
	"fmt"
	"math"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	clickSmoothDefault      = float32(5.0)
	conversionSmoothDefault = float32(2.0)
)

type FinalBudgetFactor struct {
	*mapping.Paginator
}

func (g *FinalBudgetFactor) InitLogic(name string, cfg map[string]string) (any, error) {
	g.Paginator = mapping.NewPaginator(name, cfg)
	g.Func = g.do
	return g, nil
}

func (g *FinalBudgetFactor) do(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	minBf := g.getRoiBfConfig("2")

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()

		isLaunchUpExp := ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP)
		isQuickApp := ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP)

		if isQuickApp || isLaunchUpExp {
			pandoraItem.BudgetFactor.RoiBf = g.getRoiBfV2(requestCtx, item, clickSmoothDefault, conversionSmoothDefault, minBf, "2")
		} else {
			pandoraItem.BudgetFactor.RoiBf = 1.0
		}

		pandoraItem.BudgetFactor.FinalBf = pandoraItem.BudgetFactor.CmstBf * pandoraItem.BudgetFactor.RoiBf * pandoraItem.BudgetFactor.Click2requestBf * pandoraItem.BudgetFactor.CostAdvvBf
		pandoraItem.BudgetFactor.FinalDeepBf2 = pandoraItem.BudgetFactor.CmstDeepBf * pandoraItem.BudgetFactor.RoiBf * pandoraItem.BudgetFactor.Click2requestBf

		if pandoraItem.BudgetFactor.FinalBf <= 0 {
			pandoraItem.BudgetFactor.FinalBf = 1
		}
		if pandoraItem.BudgetFactor.FinalDeepBf2 <= 0 {
			pandoraItem.BudgetFactor.FinalDeepBf2 = 1
		}
	}
	return items, nil
}

func (g *FinalBudgetFactor) getRoiBfConfig(expID string) float32 {
	minBf := float32(0.8)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_roibf_min_bf_v2", "0.8"), 32); err == nil && value > 0 {
		minBf = float32(value)
	}
	return minBf
}

func (g *FinalBudgetFactor) getRoiBfV2(requestCtx *model.FrameRequestContext, item *model.FrameItem, clickSmooth float32, conversionSmooth float32, minBf float32, expID string) float32 {
	ocpxGoal := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetOcpcGoal()

	marketAvgCVRBaseline := float32(0.08)
	if ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP) {
		marketAvgCVRBaseline = float32(0.12)
	}
	supportPcvrThreshold := marketAvgCVRBaseline * 1.2

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	cmstBf := pandoraItem.BudgetFactor.CmstBf
	if cmstBf >= minBf {
		return 1.0
	}
	dayConversion := float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion)
	dayClick := float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayClick)
	dayModelPcvrSum := pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayModelPcvrSum
	modelCVR := float32(pandoraItem.ModelCVR)

	if dayConversion <= 0 || dayClick <= 0 || dayModelPcvrSum <= 0 || modelCVR <= 0 || cmstBf <= 0 {
		return 1.0
	}

	marketCvrPcoc := dayModelPcvrSum / dayConversion
	marketModelCVR := dayModelPcvrSum / dayClick
	marketAvgCVR := dayConversion / dayClick

	pcocWeight := dayConversion / (dayConversion + conversionSmooth)
	if dayConversion > 20 {
		pcocWeight = 1.0
	}
	marketCvrPcoc = 1*(1-pcocWeight) + marketCvrPcoc*pcocWeight

	cvrWeight := dayClick / (dayClick + clickSmooth)
	if dayClick > 200 {
		cvrWeight = 1.0
	}
	marketAvgCVR = marketModelCVR*(1-cvrWeight) + marketAvgCVR*cvrWeight

	if marketAvgCVR <= 0 || marketCvrPcoc <= 0 {
		return 1.0
	}

	roi1 := modelCVR / marketCvrPcoc / marketAvgCVR

	roi2 := modelCVR / marketCvrPcoc / supportPcvrThreshold

	roi3 := marketAvgCVR / supportPcvrThreshold

	finalroi := float32(math.Pow(float64(roi1), 2)) * float32(math.Pow(float64(max(roi2, 1.0)), 2)) * float32(math.Pow(float64(max(roi3, 1.0)), 2))

	finalroi = min(max(finalroi, float32(1.0)), minBf/cmstBf)

	statsd.Increment(fmt.Sprintf("plutus-adserver-tower.quickapp_model.roibf22.%d.%s.valid.total.count", ocpxGoal, expID))
	if finalroi > 1 {
		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.quickapp_model.roibf22.%d.%s.roi1_gt_1.hit", ocpxGoal, expID), float64(finalroi))
	}

	return finalroi
}
