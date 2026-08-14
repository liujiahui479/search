package duplicatesfilter

import (
	"context"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

// @TYPE: filter
type DuplicatesFilter struct {
	*filter.TelemetryFilter
}

func (f *DuplicatesFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.filter
	return f, nil
}

func (f *DuplicatesFilter) isSkipDuplicate(zoneID int64, item *model.FrameItem) bool {
	if !zone.IsCarouselZoneID(zoneID) {
		return false
	}
	return item.GetBizItem().BidType == plutusModel.BidTypeCPM || item.GetBizItem().BidType == plutusModel.BidTypeOCPM
}

func (f *DuplicatesFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if zone.IsMIconZone(requestCtx.GetBizContext().ZoneID) {
		return items, nil
	}
	adItemMap := make(map[int64]*itemSelect, len(items))
	zoneID := requestCtx.GetBizContext().ZoneID
	resultItems := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.isSkipDuplicate(zoneID, item) {
			resultItems = append(resultItems, item)
			continue
		}

		adID := plutusModel.GetAdID(ctx, item)
		if cs, ok := adItemMap[adID]; ok && cs != nil {
			cs.item, cs.count = f.selectItem(cs.item, item, cs.count)
		} else {
			adItemMap[adID] = &itemSelect{
				item:  item,
				count: 1,
			}
		}
	}

	for _, cs := range adItemMap {
		resultItems = append(resultItems, cs.item)
	}
	return resultItems, nil
}

func (f *DuplicatesFilter) selectItem(item1 *model.FrameItem, item2 *model.FrameItem, count int) (*model.FrameItem, int) {
	plutusItem1 := plutusItem.PlutusItem(item1.GetBizItem().Pandora)
	plutusItem2 := plutusItem.PlutusItem(item2.GetBizItem().Pandora)
	var rankCtr1 = plutusItem1.Ctr
	var rankCtr2 = plutusItem2.Ctr
	if item1.GetBizItem().BidType == plutusModel.BidTypeCPM || item1.GetBizItem().BidType == plutusModel.BidTypeOCPM {
		rankCtr1 = plutusItem1.RankConvRate
		rankCtr2 = plutusItem2.RankConvRate
	}
	if rankCtr1 > rankCtr2 {
		return item1, 1
	} else if rankCtr1 < rankCtr2 {
		return item2, 1
	}
	count++
	if rand.Intn(count) == 0 {
		return item2, count
	}
	return item1, count
}
