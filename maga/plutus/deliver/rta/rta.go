package rta

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"github.com/chenyanchen/db"
)

// @TYPE: filter
type RTA struct {
	*telemetry.TelemetryFilter

	RtaKV db.KV[int64, *rtadb.RTAInfo] `inject:"rtaKV"`
}

func (rta *RTA) InitLogic(name string, config map[string]string) (any, error) {
	rta.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	rta.TelemetryFunc = rta.filter
	return rta, nil
}

func (rta *RTA) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	biddingList := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.BiddingList
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if rta.check(ctx, item, biddingList) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (rta *RTA) check(ctx context.Context, item *model.FrameItem, biddingList []*model.FrameItem) bool {
	if info, _ := rta.RtaKV.Get(ctx, item.GetBizItem().UserID); info == nil {
		return true
	}
	for _, bl := range biddingList {
		if bl.GetBizItem().CampaignID == item.GetBizItem().CampaignID {
			return true
		}
	}
	return false
}
