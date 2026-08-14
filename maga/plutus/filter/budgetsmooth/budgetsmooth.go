package budgetsmooth

import (
	"context"
	"math/rand"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

const BudgetSmoothBase = 100

type BudgetSmoothFilter struct {
	*filter.TelemetryFilter

	CampaignPtrKV db.KV[int64, int64] `inject:"campaignPtrKV"`
}

func (bs *BudgetSmoothFilter) InitLogic(name string, config map[string]string) (any, error) {
	bs.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	bs.TelemetryFilterFunc = bs.Filter
	return bs, nil
}

func (bs *BudgetSmoothFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneSearchMate {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if bs.check(ctx, item) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (bs *BudgetSmoothFilter) check(
	ctx context.Context,
	item *model.FrameItem,
) bool {
	if plutusModel.GetIndexAd(ctx, item).GetPutSpeed() == PutSpeedRaise {
		return true
	}
	if st, _ := bs.CampaignPtrKV.Get(ctx, plutusModel.GetCampaignID(ctx, item)); st >= 0 {
		return rand.Int63n(BudgetSmoothBase) < st
	}
	return true
}
