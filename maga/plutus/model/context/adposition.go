package context

import (
	"context"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	adPositionBase = 4
	adPositionUp   = 1
	adPositionDown = 2
	adPostionFor33 = 6
)

func GetRespAdPosition(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *int32 {
	zoneID := requestCtx.GetBizContext().ZoneID

	if zoneID == modelZone.AdZoneAppSearchPage {
		return typeconv.ToPointer(int32(adPostionFor33))
	}

	if zoneID == modelZone.AdZoneAppFeed && PlutusContext(requestCtx.GetBizContext().Pandora).AdIndexAdjust == "1" {
		switch plutusModel.GetUserDMPAdZoneStrategy(ctx, user) {
		case adPositionUp:
			return typeconv.ToPointer(int32(adPositionBase + 1))
		case adPositionDown:
			return typeconv.ToPointer(int32(adPositionBase - 1))
		default:
			return typeconv.ToPointer(int32(adPositionBase))
		}
	}
	return nil
}
