package black

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

const allZones = 0

//nolint:gochecknoglobals
var memberBlack = map[int64]map[int64]map[int64]struct{}{
	49370: {8: {}},
}

func isMemberBlack(memberID int64, zone int64, industry int64) bool {
	zoneBlack, memberIn := memberBlack[memberID]
	if !memberIn {
		return false
	}
	if len(zoneBlack) == 0 {
		return true
	}
	industryBlack, zoneIn := zoneBlack[zone]
	if !zoneIn {
		industryBlack, zoneIn = zoneBlack[allZones]
	}
	if !zoneIn {
		return false
	}
	if len(industryBlack) == 0 {
		return true
	}
	_, industryIn := industryBlack[industry]
	return industryIn
}

//nolint:gochecknoglobals
var industryIT = map[int64]struct{}{
	100010004: {},
	100010005: {},
	100010021: {},
	100010022: {},
	100010023: {},
	100010024: {},
	100010025: {},
	100010026: {},
	100010142: {},
	100010151: {},
}

func isITIndustry(industryID int64) bool {
	_, ok := industryIT[industryID]
	return ok
}

func (b *BlackFilterLogic) checkIndustry(ctx context.Context, requestCtx *model.FrameRequestContext, brq *BlackRequestParam, item *model.FrameItem) bool {
	return b.iPhoneITIndustry(ctx, requestCtx, brq, item)
}

const (
	brushNum         = 2
	shanghaiCityCode = 310000
)

func (b *BlackFilterLogic) iPhoneITIndustry(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	brq *BlackRequestParam,
	item *model.FrameItem,
) bool {
	if brq.ZoneID != modelZone.AdZoneAppFeed {
		return true
	}
	if brq.BrushNum > brushNum {
		return true
	}
	if brq.CityCode != shanghaiCityCode {
		return true
	}

	if !b.isDateInRange(requestCtx.GetBizContext().Timestamp.Format("2006-01-02")) {
		return true
	}
	if isITIndustry(plutusModel.GetIndexAd(ctx, item).GetIndustryID()) {
		return false
	}
	return true
}

func (b *BlackFilterLogic) isDateInRange(date string) bool {
	for _, d := range *b.singleDates {
		if d == date {
			return true
		}
	}
	return false
}
