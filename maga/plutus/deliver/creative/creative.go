package creative

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type Creative struct {
	*telemetry.TelemetryFilter

	Ray *tokendb.MysqlKV `inject:"tokenKV"`
}

func (cr *Creative) InitLogic(name string, config map[string]string) (any, error) {
	cr.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	cr.TelemetryFunc = cr.filter
	return cr, nil
}

func (cr *Creative) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if cr.check(ctx, requestCtx, user, item) {
			ret = append(ret, item)
		}
	}
	return ret, nil
}

func (cr *Creative) check(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, item *model.FrameItem) bool {

	if plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo == nil {
		return false
	}

	bidType := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.BidType

	if bidType != plutusModel.BidTypeOCPM {
		return false
	}

	if cr.Ray.ViewAsClick(item.GetBizItem().UserID) == nil {
		return false
	}

	if len(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.C2SImpTracks) > 0 {
		return false
	}

	if len(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.S2SClickTracks) == 0 {
		return false
	}

	if len(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.C2SClickTracks) > 0 {
		return false
	}
	return true
}
