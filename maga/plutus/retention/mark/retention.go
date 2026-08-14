package mark

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/retentionbudget"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/redis"
)

type Retention struct {
	Redis      redis.Client                     `inject:"redis"`
	Budget     *retentionbudget.RetentionBudget `inject:"retention_budget"`
	XGConfig   *xgconfig.XGConfig               `inject:"xg_config"`
	UserDataKV *userdatadb.RedisKV              `inject:"user_data"`
	Ray        *tokendb.MysqlKV                 `inject:"tokenKV"`
}

func (rt *Retention) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.NotOK {
		return nil
	}

	rtConfig := rt.XGConfig.DRetentionConfig()
	uuidDataMap := make(map[int64]bool, len(items))
	for _, item := range items {
		uuid := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
		rst, ok := uuidDataMap[uuid]
		cfg := rtConfig[uuid]
		if !ok {
			if cfg != nil && cfg.CostBearer != xgconfig.CostBearerCustomer {
				rst = false
			} else {
				cost, nextRetainCost := rt.getCost(ctx, item.GetBizItem().UserID)
				nextRetainRatio, _ := rt.UserDataKV.NextRetainRate(ctx, item.GetBizItem().UserID)
				rst = checkUUID(requestCtx, uuid, cfg, &checkData{
					budget:          rt.Budget.Get(uuid),
					nextRetainRatio: nextRetainRatio,
					userCost:        cost,
					retainCost:      nextRetainCost,
				})
			}
			uuidDataMap[uuid] = rst
		}
		if rst {
			plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark = true
			plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RankMark = true
			plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Config = cfg
		}
	}
	return nil
}

func (rt *Retention) getCost(ctx context.Context, id int64) (float64, float64) {
	conv := "install"
	if cfg := rt.Ray.GetView5311()[id]; cfg != nil {
		conv = cfg.Conv
	}
	r := rt.UserDataKV.GetByID(ctx, id, conv)
	if r == nil {
		return 0, 0
	}
	return r.Cost, r.NextRetainCost
}
