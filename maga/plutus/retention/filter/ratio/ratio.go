package ratio

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const retentionBucket = "plutus-adserver-service.retention.uuid.%d.%s.count"

type RetentionRatioFilter struct {
	UserDataKV *userdatadb.RedisKV `inject:"deliverUserDataKV"`
	Ray        *tokendb.MysqlKV    `inject:"tokenKV"`
}

func (f *RetentionRatioFilter) ProcessFilter(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		cfg := pandoraItem.Retention.Config
		if cfg == nil {
			result = append(result, item)
			continue
		}

		userID := int64(pandoraItem.IndexAd.GetUserID())
		if cfg.TargetNextDayRetentionRate > 0 {
			actualRate, ok := f.UserDataKV.NextRetainRate(ctx, userID)
			if !ok {
				statsd.Increment(fmt.Sprintf(retentionBucket, cfg.ProductUUID, "no_ratio_reached"))
				continue
			}
			if actualRate*100 >= float64(cfg.TargetNextDayRetentionRate) {
				statsd.Increment(fmt.Sprintf(retentionBucket, cfg.ProductUUID, "ratio_reached"))
				continue
			}
		}

		if cfg.CostBearer == xgconfig.CostBearerCustomer {
			cost, nextRetainCost := f.getCost(ctx, userID)
			if cfg.FollowUpCostRatio > 0 && cost > 0 {
				if nextRetainCost/cost*100 > float64(cfg.FollowUpCostRatio) {
					statsd.Increment(fmt.Sprintf(retentionBucket, cfg.ProductUUID, "retain_cost"))
					continue
				}
			}
		}

		result = append(result, item)
	}
	return result, nil
}

func (f *RetentionRatioFilter) getCost(ctx context.Context, id int64) (float64, float64) {
	conv := "install"
	if cfg := f.Ray.GetView5311()[id]; cfg != nil {
		conv = cfg.Conv
	}
	r := f.UserDataKV.GetByID(ctx, id, conv)
	if r == nil {
		return 0, 0
	}
	return r.Cost, r.NextRetainCost
}
