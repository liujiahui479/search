package algfactor

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/zplus/ray"
	support_strategy "git.in.zhihu.com/ad-engine/zplus/support"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/commondb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type Logic struct {
	*mapping.Paginator

	OcpcBfKV          db.KV[int64, float64]      `inject:"ocpcBfKV"`
	CommonMgetRedisKv db.BatchKV[string, string] `inject:"commonMgetRedisKv"`
	DeleteSupport     bool                       `option:"delete_support"`

	supprotiveStrategyCache *support_strategy.SupportiveStrategyImpl
}

func NewLogic(
	name string,
	config map[string]string,
	algFactorKV db.KV[int64, float64],
	supportiveStrategyCache *support_strategy.SupportiveStrategyImpl,
) *Logic {
	logic := &Logic{
		Paginator:               mapping.NewPaginator(name, config),
		OcpcBfKV:                algFactorKV,
		supprotiveStrategyCache: supportiveStrategyCache,
	}
	logic.Func = logic.do
	var err error
	logic.DeleteSupport, err = strconv.ParseBool(config["delete_support"])
	if err != nil {
		logic.DeleteSupport = false
	}
	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.do
	l.supprotiveStrategyCache = support_strategy.NewSupportiveStrategyImpl(ray.RayZplusTokenCache)
	return l, nil
}

func (l *Logic) do(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, itemList []*model.FrameItem) ([]*model.FrameItem, error) {
	zone := reqCtx.GetBizContext().ZoneID
	date := reqCtx.GetBizContext().Timestamp.Format("20060102")
	isLifecycleBfExp := l.isLifecycleBfExp(reqCtx)
	v2OcpcBfMap := make(map[int64]float64)
	if isLifecycleBfExp {
		v2OcpcBfMap = l.getOcpcBfV2(ctx, reqCtx, itemList, date)
	}
	for _, item := range itemList {

		weightFactor, costFactor := l.getRaySupportFactors(item, zone)

		ocpcBf := l.getOcpcBf(ctx, reqCtx, item, date, v2OcpcBfMap)
		algFactor := l.buildAlgFactor(item, ocpcBf, 0, 0, weightFactor, costFactor, 1.0)
		zplusItem.ZplusItem3(item).GetRanking().AlgFactor = algFactor
	}

	return itemList, nil
}

func (l *Logic) getRaySupportFactors(item *model.FrameItem, zone int64) (weightFactor, costFactor float64) {
	if l.DeleteSupport {
		return defaultWeightedFactor, defaultCostFactor
	}
	zplusItem := zplusItem.ZplusItem3(item)
	adItem := item.GetBizItem()

	return l.supprotiveStrategyCache.GetSupportFactories(&support_strategy.SupportiveParam{
		AdvertiserID: adItem.UserID,
		CreativeID:   adItem.CreativeID,
		IndustryID:   zplusItem.Promotion.UserIndustryID,
		ZoneID:       zone,
		ContentLevel: zplusItem.Content.Level,
		CostType:     zplusItem.Promotion.SearchCostType,
	})
}

func (l *Logic) getOcpcBf(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, date string, v2OcpcBfMap map[int64]float64) float64 {
	if len(v2OcpcBfMap) > 0 {

		creativeID := item.GetBizItem().CreativeID
		if ocpcBf, ok := v2OcpcBfMap[creativeID]; ok && ocpcBf >= 0 {
			return ocpcBf
		}
		return defaultOcpcBf
	}

	ocpcBf, err := l.OcpcBfKV.Get(ctx, item.GetBizItem().CreativeID)
	if err != nil || ocpcBf < 0 {
		return defaultOcpcBf
	}

	return ocpcBf
}

func (l *Logic) getOcpcBfV2(ctx context.Context, requestCtx *model.FrameRequestContext, itemList []*model.FrameItem, date string) map[int64]float64 {
	redisKeys := make([]string, 0, len(itemList))
	keyCreativeIDMap := make(map[string]int64, len(itemList))
	for _, item := range itemList {
		creativeID := item.GetBizItem().CreativeID
		key := fmt.Sprintf(ocpcBfRedisKeyFormatV2, date, creativeID)
		if _, ok := keyCreativeIDMap[key]; ok {
			continue
		}
		keyCreativeIDMap[key] = creativeID
		redisKeys = append(redisKeys, key)
	}

	if len(redisKeys) == 0 {
		return nil
	}

	result, err := l.CommonMgetRedisKv.Get(ctx, redisKeys)
	if err != nil {
		log.Errorf(ctx, "AlgFactorLogic getOcpcBfV2 mget error: %v", err)
		return nil
	}

	ocpcBfMap := make(map[int64]float64, len(keyCreativeIDMap))
	for key, creativeID := range keyCreativeIDMap {
		ocpcBf := defaultOcpcBf
		if val, ok := result[key]; ok && !commondb.IsNegativeCacheValue(val) {
			ocpcBf = cast.ToFloat64(val)
		}
		ocpcBfMap[creativeID] = ocpcBf
	}

	return ocpcBfMap
}

func (l *Logic) isLifecycleBfExp(requestCtx *model.FrameRequestContext) bool {

	return requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_lifecycle_bf"] == "1"
}

func (l *Logic) buildAlgFactor(_ *model.FrameItem, bf, bootFactor, _, weightedFactor, costFactor, eCPCFactor float64) *zplusItem.AlgFactor {

	return &zplusItem.AlgFactor{
		OcpcBf:     bf,
		Ecpc:       eCPCFactor,
		Boot:       bootFactor,
		Cost:       costFactor,
		WeightCoef: weightedFactor,
		BootFactor: bootFactor,
		CostFactor: costFactor,
	}
}
