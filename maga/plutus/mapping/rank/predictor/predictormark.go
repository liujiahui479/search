package predictor

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativezoneactiondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/zoneactiondb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/chenyanchen/db"
)

type PredictMarkLogic struct {
	CreativeZoneActionKV db.KV[creativezoneactiondb.Key, *plutusModel.ActionData] `inject:"creativeZoneActionKV"`
	ZoneActionKV         db.KV[zoneactiondb.Key, *plutusModel.ActionData]         `inject:"zoneActionKV"`
}

func (p *PredictMarkLogic) Load(ctx context.Context, name string, config map[string]string) error {
	return nil
}

func (p *PredictMarkLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	p.mark(ctx, requestCtx, items)
	return nil
}

func (p *PredictMarkLogic) mark(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) {
	var predictorLen int64
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult {
			predictorLen++
		}
	}

	emptyEnd := false
	zoneID := requestCtx.GetBizContext().ZoneID
	if predictorLen == 0 {

		emptyEnd = zoneID != modelZone.AdZoneAppSearchPage
		statsd.Increment(fmt.Sprintf(ctr2AdReturnEmpty, zae.Service(), requestCtx.GetBizContext().PlatformType, zoneID))
	}

	if predictorLen == 0 && !emptyEnd {
		p.parseDefault(ctx, requestCtx, items)
	}
}

func (p *PredictMarkLogic) parseDefault(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) {
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, item := range items {
		if !plutusModel.GetIndexCreative(ctx, item).GetIsNormalTarget() {
			continue
		}

		plutusModel.SetCtr(ctx, item, p.constructDefaultCtr(ctx, requestCtx, zoneID, item))
	}
}

func (p *PredictMarkLogic) constructDefaultCtr(ctx context.Context, _ *model.FrameRequestContext, zoneID int64, item *model.FrameItem) float64 {
	if !(zone.ExcludeZone(zoneID)) {
		return 0
	}

	bidType := plutusModel.GetBidType(ctx, item)
	if bidType == plutusModel.BidTypeOCPC && plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
		return 0
	}
	if bidType == plutusModel.BidTypeOCPM {
		return 0
	}
	if bidType == plutusModel.BidTypeCPM {
		return 0
	}

	if ctr := p.getYesterday(ctx, plutusModel.GetCreativeID(ctx, item), zoneID); ctr > 0 {
		return ctr
	}
	return p.getZone(ctx, zoneID)
}

func (p *PredictMarkLogic) getYesterday(ctx context.Context, creativeID int64, zoneID int64) float64 {
	if actionData, err := p.CreativeZoneActionKV.Get(ctx, creativezoneactiondb.Key{
		Date:       yesterday(),
		CreativeID: creativeID,
		ZoneID:     zoneID,
	}); err == nil && actionData != nil && actionData.Views != 0 {
		return float64(actionData.Clicks) / float64(actionData.Views)
	}
	return 0
}

func (p *PredictMarkLogic) getZone(ctx context.Context, zoneID int64) float64 {
	if actionData, err := p.ZoneActionKV.Get(ctx, zoneactiondb.Key{
		Date:   yesterday(),
		ZoneID: zoneID,
	}); err == nil && actionData != nil && actionData.Views != 0 {
		return float64(actionData.Clicks) / float64(actionData.Views)
	}
	return 0
}
