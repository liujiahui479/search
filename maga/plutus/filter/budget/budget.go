package budget

import (
	"context"
	"fmt"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	zmMaxServingLevel = 76
	maxServingLevel   = 4

	channelYanXuanAlliance = int64(1708)
	channelEffectGame      = int64(1721)
	channelYanYanAlliance  = int64(1726)

	trafficSourceIn  = 1
	trafficSourceOut = 2

	budgetProbabilityBase = 100
	budgetProbability1    = 50
	budgetProbability2    = 10

	userNoBudget = "plutus-adserver-service.filter.budget.no_budget.user.%d.count"
)

func bypassZhiMengAllianceBudgetRatioLimit(channelID int64) bool {
	switch channelID {
	case channelYanXuanAlliance, channelEffectGame, channelYanYanAlliance:
		return true
	default:
		return false
	}
}

type BudgetFilterLogic struct {
	*filter.TelemetryFilter

	Ray          *tokendb.MysqlKV `inject:"tokenKV"`
	QaBudgetProb *BudgetProb
}

func NewBudgetFilterLogic(name string, config map[string]string) *BudgetFilterLogic {
	f := &BudgetFilterLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (b *BudgetFilterLogic) InitLogic(name string, config map[string]string) (any, error) {
	b.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	b.TelemetryFilterFunc = b.Filter

	if err := apollo.Monitoring("application", "qa_budget", apollo.ParseAsJSON[BudgetProb], &b.QaBudgetProb); err != nil {
		return nil, err
	}
	return b, nil
}

func (b *BudgetFilterLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	zoneID := requestCtx.GetBizContext().ZoneID
	cache := make(map[int64]bool)
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if b.check(ctx, requestCtx, item, zoneID, cache) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (b *BudgetFilterLogic) check(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, zoneID int64, cache map[int64]bool) bool {
	indexAd := plutusModel.GetIndexAd(ctx, item)
	campaignID := plutusModel.GetCampaignID(ctx, item)
	trafficSource := indexAd.GetTrafficSource()
	zmServingLevel := indexAd.GetZmServingLevel()
	userServingLevel := indexAd.GetUserServingLevel()
	campaignServingLevel := indexAd.GetCampaignServingLevel()
	bizItem := item.GetBizItem()
	percent, rayCfg := b.Ray.SSPDeliver()[bizItem.UserID]

	if campaignServingLevel == maxServingLevel || userServingLevel == maxServingLevel {
		statsd.Increment(fmt.Sprintf(userNoBudget, item.GetBizItem().UserID))
		return false
	}

	if rayCfg && zoneID == modelZone.AdZoneZhiMengFeed {
		if rst, ok := cache[campaignID]; ok {
			return rst
		}

		if rand.Intn(100) >= percent {
			cache[campaignID] = false
			return false
		}
	}

	if zoneID == modelZone.AdZoneZhiMengFeed && trafficSource == trafficSourceIn && indexAd.GetBusinessType() != creativedb.BusinessTypeZM && !rayCfg && !bypassZhiMengAllianceBudgetRatioLimit(requestCtx.GetBizContext().ChannelID) {
		if rst, ok := cache[campaignID]; ok {
			return rst
		}

		ret := b.checkZhiMengBudget(userServingLevel, campaignServingLevel, zmServingLevel)
		cache[campaignID] = ret
		return ret
	}

	if rst, ok := cache[campaignID]; ok {
		return rst
	}

	ratio := b.getRatio(userServingLevel, campaignServingLevel, item)
	if ratio == budgetProbabilityBase {
		cache[campaignID] = true
		return true
	}

	ret := rand.Intn(budgetProbabilityBase) < ratio
	cache[campaignID] = ret
	return ret
}

func (b *BudgetFilterLogic) getZhiMengRatio(userLevel, campaignLevel, zmLevel int64) int {
	if (userLevel == 0 || userLevel == 1) && (campaignLevel == 0 || campaignLevel == 1) && (zmLevel == 0 || zmLevel == 1) {
		return budgetProbabilityBase
	}
	if (userLevel == 0 || userLevel == 2) && (campaignLevel == 0 || campaignLevel == 2) && (zmLevel == 0 || zmLevel == 2) {
		return budgetProbability1
	}
	return budgetProbability2
}

func (b *BudgetFilterLogic) getRatio(userLevel, campaignLevel int64, item *model.FrameItem) int {
	if (userLevel == 0 || userLevel == 1) && (campaignLevel == 0 || campaignLevel == 1) {
		return budgetProbabilityBase
	}
	if (userLevel == 0 || userLevel == 2) && (campaignLevel == 0 || campaignLevel == 2) {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
			return b.QaBudgetProb.Prob1
		}
		return budgetProbability1
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
		return b.QaBudgetProb.Prob2
	}
	return budgetProbability2
}

func (b *BudgetFilterLogic) checkZhiMengBudget(userServingLevel, campaignServingLevel, zmServingLevel int64) bool {
	if zmServingLevel == zmMaxServingLevel {
		return false
	}
	ratio := b.getZhiMengRatio(userServingLevel, campaignServingLevel, zmServingLevel)
	if ratio == budgetProbabilityBase {
		return true
	}
	ret := rand.Intn(budgetProbabilityBase) < ratio
	return ret
}
