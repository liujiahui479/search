package bf

import (
	"context"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/commondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

type DeepBudgetFactor struct {
	*mapping.Paginator

	CommonMgetRedisKv db.BatchKV[string, string] `inject:"commonMgetRedisKv"`
}

func (g *DeepBudgetFactor) InitLogic(name string, cfg map[string]string) (any, error) {
	g.Paginator = mapping.NewPaginator(name, cfg)
	g.Func = g.do
	return g, nil
}

func (g *DeepBudgetFactor) do(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	date := requestCtx.GetBizContext().Timestamp.Format("20060102")
	keyItemMap := make(map[string][]*model.FrameItem, len(items))
	redisKeys := make([]string, 0, len(items))

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.BudgetFactor.CmstDeepBf = 1.0
		if pandoraItem.IndexAd.GetOcpcGoal() != int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT) {
			continue
		}
		key := getRedisKeyByFormat(requestCtx, item, date, deepRedisKeyFormat)
		redisKeys = append(redisKeys, key)
		keyItemMap[key] = append(keyItemMap[key], item)
	}

	if len(redisKeys) == 0 {
		return items, nil
	}

	result, err := g.CommonMgetRedisKv.Get(ctx, redisKeys)
	if err != nil {
		log.Errorf(ctx, "DeepBudgetFactor mget error: %v", err)
		return items, nil
	}

	for key, itemList := range keyItemMap {
		bf := float32(1.0)
		fallbackBf := float32(1.0)
		if len(itemList) > 0 {
			fallbackBf = plutusItem.PlutusItem(itemList[0].GetBizItem().Pandora).BudgetFactor.WholeCmstDeepBf
			if fallbackBf > 0 {
				bf = fallbackBf
			}
		}
		if val, ok := result[key]; ok && !commondb.IsNegativeCacheValue(val) {
			bf = cast.ToFloat32(val)
		}
		for _, item := range itemList {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			pandoraItem.BudgetFactor.CmstDeepBf = bf
		}
	}

	return items, nil
}
