package bf

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

const (
	FieldCost      = "cost"
	RedisKeyFormat = "ad-effect:quick-app:ad:action:%s:" + ExternalBFZone + ":%d"
)

type FillItemBfTypeLogic struct {
	*mapping.Logger

	AdidInfoKV db.BatchKV[string, map[string]string] `inject:"adidInfoKVItemBfTypeLogic"`
}

func (f *FillItemBfTypeLogic) InitLogic(name string, cfg map[string]string) (any, error) {
	f.Logger = mapping.NewLogger(name, cfg)
	f.LogFunc = f.fill
	return f, nil
}

func (f *FillItemBfTypeLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	redisCtx := context.Background()
	date := time.Now().Format("20060102")
	isInnerTraffic := requestCtx.GetBizContext().ZoneID != zone.AdZoneZhiMengFeed

	keyItemMap := make(map[string][]*model.FrameItem, len(items))
	redisKeys := make([]string, 0, len(items))
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.ExternalCost = 0
		pandoraItem.ExternalAdvv = 0
		pandoraItem.BudgetFactor.CmstBFType = CmstBFTypeDefault
		adID := plutusModel.GetAdID(ctx, item)
		redisKey := fmt.Sprintf(RedisKeyFormat, date, adID)
		if _, ok := keyItemMap[redisKey]; !ok {
			redisKeys = append(redisKeys, redisKey)
		}
		keyItemMap[redisKey] = append(keyItemMap[redisKey], item)
	}

	if len(redisKeys) == 0 {
		return items, nil
	}

	result, err := f.AdidInfoKV.Get(redisCtx, redisKeys)
	if err != nil {
		log.Errorf(ctx, "FillItemBfTypeLogic batch get error: %v", err)
		return items, nil
	}

	for key, itemList := range keyItemMap {
		fields := result[key]
		if len(fields) == 0 {
			continue
		}
		cost, hasCost := getCOCostFromFields(fields)
		for _, item := range itemList {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			pandoraItem.ExternalAdvv = getHopeCostFromFields(fields, pandoraItem)
			if !hasCost {
				continue
			}
			pandoraItem.ExternalCost = cost
			if pandoraItem.ExternalCost <= 0 {
				continue
			}
			if isInnerTraffic {
				pandoraItem.BudgetFactor.CmstBFType = CmstBFTypeInner
			} else {
				pandoraItem.BudgetFactor.CmstBFType = CmstBFTypeOuter
			}
		}
	}
	return items, nil
}

func getHopeCostFromFields(m map[string]string, pandoraItem *plutusItem.Item) float32 {
	field := GetHopeCostRedisField(
		pandoraItem.IndexAd.GetOcpcGoal(),
		pandoraItem.IndexAd.GetTargetType(),
		int64(pandoraItem.IndexAd.GetBidType()),
	)
	v, ok := parseExternalFloatField(m, field)
	if !ok {
		return 0
	}
	return max(v, 0)
}

func getCOCostFromFields(m map[string]string) (float32, bool) {
	if len(m) == 0 {
		return 0, false
	}
	v, ok := parseExternalFloatField(m, FieldCost)
	return max(v, 0), ok
}

func parseExternalFloatField(m map[string]string, field string) (float32, bool) {
	vStr, ok := m[field]
	if !ok || vStr == "" {
		return 0, false
	}

	v, parseErr := strconv.ParseFloat(vStr, 32)
	if parseErr != nil {
		return 0, false
	}
	return float32(v), true
}
