package bf

import (
	"context"
	"fmt"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/commondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

type FillWholeDeepBfLogic struct {
	*mapping.Logger

	CommonMgetRedisKv db.BatchKV[string, string] `inject:"commonMgetRedisKv"`
}

func (f *FillWholeDeepBfLogic) InitLogic(name string, cfg map[string]string) (any, error) {
	f.Logger = mapping.NewLogger(name, cfg)
	f.LogFunc = f.fill
	return f, nil
}

func (f *FillWholeDeepBfLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	date := requestCtx.GetBizContext().Timestamp.Format("20060102")
	keyItemMap := make(map[string][]*model.FrameItem, len(items))
	redisKeys := make([]string, 0, len(items))

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.BudgetFactor.WholeCmstDeepBf = 1.0
		if pandoraItem.IndexAd.GetOcpcGoal() != int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT) {
			continue
		}
		key := fmt.Sprintf(deepRedisKeyFormat, WholeBFZone, date, item.GetBizItem().AdID)
		if _, ok := keyItemMap[key]; !ok {
			redisKeys = append(redisKeys, key)
		}
		keyItemMap[key] = append(keyItemMap[key], item)
	}

	if len(redisKeys) == 0 {
		return items, nil
	}

	result, err := f.CommonMgetRedisKv.Get(ctx, redisKeys)
	if err != nil {
		log.Errorf(ctx, "FillWholeDeepBfLogic mget error: %v", err)
		return items, nil
	}

	for key, itemList := range keyItemMap {
		wholeBf := float32(1.0)
		if val, ok := result[key]; ok && !commondb.IsNegativeCacheValue(val) {
			wholeBf = cast.ToFloat32(val)
		}
		for _, item := range itemList {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			pandoraItem.BudgetFactor.WholeCmstDeepBf = wholeBf
		}
	}

	return items, nil
}
