package bf

import (
	"context"
	"fmt"
	"hash/crc32"
	"math"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/commondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

const (
	WholeBFZone        = "-13"
	ExternalBFZone     = "-12"
	InternalBFZone     = "-11"
	redisKeyFormat     = "ad-effect-pid-offline-java:%s:test:%s:%d"
	deepRedisKeyFormat = "ad-effect-pid-offline-java:%s:deeptest:%s:%d"

	leagueEffectItemExpAderMapKey = "league_effect_item_exp_ader_map"

	CmstBFTypeInner   = -11
	CmstBFTypeOuter   = -12
	CmstBFTypeDefault = -13
)

type BudgetFactor struct {
	*mapping.Paginator

	CommonMgetRedisKv              db.BatchKV[string, string] `inject:"commonMgetRedisKv"`
	LeagueEffectItemExpAderMapConf *map[int64]bool
}

func (g *BudgetFactor) InitLogic(name string, cfg map[string]string) (any, error) {
	g.Paginator = mapping.NewPaginator(name, cfg)
	g.Func = g.do

	config.SubscribeToNamespaces(context.Background(), apollo.ZPlusAlgRoute)
	if err := apollo.Monitoring(apollo.ZPlusAlgRoute, leagueEffectItemExpAderMapKey, parseLeagueEffectItemExpAderMap, &g.LeagueEffectItemExpAderMapConf); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *BudgetFactor) do(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	bizCtx := requestCtx.GetBizContext()
	date := bizCtx.Timestamp.Format("20060102")

	clickToRequestThreshold, clickToRequestThresholdRatio := g.getQuickAppBfConfig()

	g.fillCmstBf(ctx, requestCtx, items, date)
	g.fillOtherBf(ctx, requestCtx, items, date, clickToRequestThreshold, clickToRequestThresholdRatio)

	return items, nil
}

func (g *BudgetFactor) fillCmstBf(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem, date string) {
	keyItemMap := make(map[string][]*model.FrameItem, len(items))
	redisKeys := make([]string, 0, len(items))
	leagueEffectItemExpStartToken := config.GetIntByNamespace(apollo.ZPlusAlgRoute, "league_start_effect_item_exp_token", 0)
	leagueEffectItemExpEndToken := config.GetIntByNamespace(apollo.ZPlusAlgRoute, "league_end_effect_item_exp_token", 0)
	leagueEffectItemExpAderMap := g.LeagueEffectItemExpAderMapConf

	for _, item := range items {

		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.BudgetFactor.ItemExpGroup = g.getGroupId(item.GetBizItem().AdID)
		if inItemExpTokenRange(pandoraItem.BudgetFactor.ItemExpGroup, leagueEffectItemExpStartToken, leagueEffectItemExpEndToken) || (leagueEffectItemExpAderMap != nil && (*leagueEffectItemExpAderMap)[item.GetBizItem().UserID]) {
			pandoraItem.BudgetFactor.IsItemLeagueEffectExpGroup = true
		}
		pandoraItem.BudgetFactor.CmstBf = 1.0

		if pandoraItem.BudgetFactor.IsItemLeagueEffectExpGroup {

			switch pandoraItem.BudgetFactor.CmstBFType {
			case CmstBFTypeInner:
				pandoraItem.BudgetFactor.CmstBf = pandoraItem.BudgetFactor.InnerCmstBf
			case CmstBFTypeOuter:
				pandoraItem.BudgetFactor.CmstBf = pandoraItem.BudgetFactor.OuterCmstBf
			case CmstBFTypeDefault:
				pandoraItem.BudgetFactor.CmstBf = pandoraItem.BudgetFactor.WholeCmstBf
			default:
				pandoraItem.BudgetFactor.CmstBf = 1.0
				costType := pandoraItem.IndexAd.GetBidType()
				if costType == plutusModel.BidTypeOCPM || costType == plutusModel.BidTypeOCPC {
					log.Errorf(ctx, "fillCmstBfV2 unknown bfType: %v, adID: %v", pandoraItem.BudgetFactor.CmstBFType, item.GetBizItem().AdID)
				}
			}
		} else {

			key := getRedisKeyByFormat(requestCtx, item, date, redisKeyFormat)
			redisKeys = append(redisKeys, key)
			keyItemMap[key] = append(keyItemMap[key], item)

		}
	}

	if len(redisKeys) == 0 {
		return
	}

	result, err := g.CommonMgetRedisKv.Get(ctx, redisKeys)
	if err != nil {
		log.Errorf(ctx, "BudgetFactor mget error: %v", err)
		return
	}

	for key, itemList := range keyItemMap {
		bf := float32(1.0)
		fallbackBf := float32(1.0)
		if len(itemList) > 0 {
			fallbackBf = plutusItem.PlutusItem(itemList[0].GetBizItem().Pandora).BudgetFactor.WholeCmstBf
			if fallbackBf > 0 {
				bf = fallbackBf
			}
		}
		if val, ok := result[key]; ok && !commondb.IsNegativeCacheValue(val) {
			bf = cast.ToFloat32(val)
		}
		for _, item := range itemList {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			pandoraItem.BudgetFactor.CmstBf = bf
		}
	}
}

func inItemExpTokenRange(groupID int8, startToken, endToken int) bool {
	return groupID >= cast.ToInt8(startToken) && groupID <= cast.ToInt8(endToken)
}

func parseLeagueEffectItemExpAderMap(value string) (map[int64]bool, error) {
	if value == "" {
		return map[int64]bool{}, nil
	}
	aderIDs, err := apollo.ParseAsJSON[[]int64](value)
	if err != nil {
		return nil, err
	}
	aderMap := make(map[int64]bool, len(aderIDs))
	for _, aderID := range aderIDs {
		aderMap[aderID] = true
	}
	return aderMap, nil
}

func (g *BudgetFactor) fillOtherBf(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem, date string, clickToRequestThreshold int64, clickToRequestThresholdRatio float32) {
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
		pandoraItem.BudgetFactor.Click2requestBf = 1.0
		if ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP) {
			pandoraItem.BudgetFactor.Click2requestBf = g.getClick2requestBf(item, clickToRequestThreshold, clickToRequestThresholdRatio)
		} else {

			pandoraItem.BudgetFactor.Click2requestBf = 1.0
		}

		pandoraItem.BudgetFactor.CostAdvvBf = 1.0
		if pandoraItem.BudgetFactor.IsItemLeagueEffectExpGroup {
			if pandoraItem.BudgetFactor.ItemExpGroup == 3 || pandoraItem.BudgetFactor.ItemExpGroup == 4 || pandoraItem.BudgetFactor.ItemExpGroup == 5 {
				pandoraItem.BudgetFactor.CostAdvvBf = g.getCostAdvvBf(requestCtx, item)
			}
		} else {
			pandoraItem.BudgetFactor.CostAdvvBf = 1.0
		}
	}
}

func (g *BudgetFactor) getCostAdvvBf(requestCtx *model.FrameRequestContext, item *model.FrameItem) float32 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	conversionPrice := float32(pandoraItem.IndexAd.GetConversionPrice())
	cost := pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayCost
	advv := pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayHopeCost
	cmstBfDecay := float32(math.Min(1.0, 1/float64(pandoraItem.BudgetFactor.CmstBf)))

	result := float32(1.0)

	if pandoraItem.BudgetFactor.CmstBFType != CmstBFTypeOuter {
		return result
	}

	if advv == 0 {

		if cost > 2.0*conversionPrice {
			requestID := requestCtx.GetCommonContext().RequestId()
			seed := fmt.Sprintf("%s_%d", requestID, item.GetBizItem().AdID)
			if crc32.ChecksumIEEE([]byte(seed))%100 < 3 {
				result = cmstBfDecay
			} else {
				result = cmstBfDecay * 0.03333333
			}
		}
	} else {
		if cost < 0.8*advv {
			result = 1.0
		} else if cost > 30*advv {

			requestID := requestCtx.GetCommonContext().RequestId()
			seed := fmt.Sprintf("%s_%d", requestID, item.GetBizItem().AdID)
			if crc32.ChecksumIEEE([]byte(seed))%100 < 30 {
				result = cmstBfDecay
			} else {
				result = cmstBfDecay * 0.03333333
			}
		}
	}

	return result
}

func (g *BudgetFactor) getGroupId(adId int64) int8 {
	hash := g.getGroupIDByCRC32(adId)
	groupID := int64(hash) % 10
	return int8(groupID + 1)
}

func (g *BudgetFactor) getGroupIDByCRC32(adId int64) uint32 {
	str := strconv.FormatInt(adId, 10)
	hash := crc32.ChecksumIEEE([]byte(str))

	return hash
}

func getRedisBFZoneID(thirdZoneID, bundleID string) string {
	if bundleID == "" {
		return thirdZoneID
	}
	return fmt.Sprintf("%s:%s", thirdZoneID, bundleID)
}

func getRedisKeyByFormat(requestCtx *model.FrameRequestContext, item *model.FrameItem, date string, keyFormat string) string {
	adID := item.GetBizItem().AdID
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	switch pandoraItem.BudgetFactor.CmstBFType {
	case CmstBFTypeInner:
		return fmt.Sprintf(keyFormat, InternalBFZone, date, adID)
	case CmstBFTypeOuter:
		bizCtx := requestCtx.GetBizContext()
		return fmt.Sprintf(keyFormat, getRedisBFZoneID(bizCtx.ThirdZoneID, bizCtx.BundleID), date, adID)
	case CmstBFTypeDefault:
		return fmt.Sprintf(keyFormat, WholeBFZone, date, adID)
	default:
		log.Errorf(context.Background(), "getRedisKeyByFormat unknown bfType: %d, adID: %d", pandoraItem.BudgetFactor.CmstBFType, adID)
		return fmt.Sprintf(keyFormat, WholeBFZone, date, adID)
	}
}

func (g *BudgetFactor) getQuickAppBfConfig() (int64, float32) {
	clickToRequestThreshold := int64(config.GetIntByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_click_to_request_threshold", 60))
	clickToRequestThresholdRatio := float32(0.05)
	if value, err := strconv.ParseFloat(config.GetStringByNamespace(apollo.ZPlusAlgRoute, "quickappmodel_pcoc_click_to_request_threshold_ratio", "0.05"), 32); err == nil {
		clickToRequestThresholdRatio = float32(value)
	}
	return clickToRequestThreshold, clickToRequestThresholdRatio
}

func (g *BudgetFactor) getClick2requestBf(item *model.FrameItem, clickToRequestThreshold int64, clickToRequestThresholdRatio float32) float32 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayClick <= 0 {
		return 1.0
	}
	click2requestRatio := max(float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayRequest), 1) / float32(pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayClick)
	if (pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayClick >= clickToRequestThreshold || pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayView >= clickToRequestThreshold*4) && click2requestRatio < clickToRequestThresholdRatio {
		return click2requestRatio
	}
	return 1.0
}
