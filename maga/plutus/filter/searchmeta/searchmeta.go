package searchmeta

import (
	"context"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: filter
type SearchMetaRankLogic struct {
	*filter.TelemetryFilter
}

func NewSearchMetaRankLogic(name string, config map[string]string) *SearchMetaRankLogic {
	res := &SearchMetaRankLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	res.TelemetryFilterFunc = res.rank
	return res
}

func (p *SearchMetaRankLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	p.TelemetryFilterFunc = p.rank
	return p, nil
}

func (p *SearchMetaRankLogic) rank(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	distinctCreativeItems := p.removeDuplicatesCreative(ctx, requestCtx.GetBizContext().ZoneID, items)

	adCount := p.adCount(ctx, requestCtx)

	resultItems := make([]*model.FrameItem, 0, adCount)
	for len(resultItems) < adCount {

		item := p.selectCreative(ctx, requestCtx, distinctCreativeItems, resultItems)
		if item == nil {
			break
		}

		price := plutusModel.GetBidPrice(ctx, item)
		cpcBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor

		plutusModel.SetCtr(ctx, item, 0)

		plutusModel.SetPrice(ctx, item, price)

		plutusModel.SetSuggestion(ctx, item, plutusModel.RankSuggestionCPC)
		if price < cpcBidFloor {
			plutusModel.SetBidPrice(ctx, item, cpcBidFloor)
		} else {
			plutusModel.SetBidPrice(ctx, item, price)
		}

		resultItems = append(resultItems, item)
	}

	return resultItems, nil
}

func (p *SearchMetaRankLogic) adCount(ctx context.Context, requestCtx *model.FrameRequestContext) int {
	if adSlotPositions := requestCtx.GetBizContext().AdSlotPositions; len(adSlotPositions) > 0 {
		return len(adSlotPositions)
	}

	return 1
}

func (p *SearchMetaRankLogic) selectCreative(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem, retList []*model.FrameItem) (ret *model.FrameItem) {
	count := 0
	var maxPrice float64

	for _, item := range items {
		bidPrice := plutusModel.GetBidPrice(ctx, item)
		if bidPrice < maxPrice {
			continue
		}

		if plutusModel.IsExclude(ctx, item, retList) {
			continue
		}

		if bidPrice > maxPrice {
			ret = item
			count = 1
			maxPrice = bidPrice
		} else {
			count++
			if rand.Intn(count) == 0 {
				ret = item
			}
		}
	}
	return ret
}

const randCnt = 2

func (p *SearchMetaRankLogic) removeDuplicatesCreative(ctx context.Context, zoneID int64, items []*model.FrameItem) (distinctCreativeItems []*model.FrameItem) {
	creativeItemMap := make(map[int64]*model.FrameItem, len(items))

	for _, item := range items {
		bidType := plutusModel.GetBidType(ctx, item)
		adID := plutusModel.GetAdID(ctx, item)

		if bidType != plutusModel.BidTypeCPC {
			log.Errorf(ctx, "SearchMetaRankLogic search mate zone[%d] adid[%d] bid_type[%d]", zoneID, adID, bidType)
			continue
		}

		if _, ok := creativeItemMap[adID]; !ok || rand.Intn(randCnt) == 0 {
			creativeItemMap[adID] = item
		}
	}

	distinctCreativeItems = make([]*model.FrameItem, 0, len(creativeItemMap))
	for _, item := range creativeItemMap {
		distinctCreativeItems = append(distinctCreativeItems, item)
	}
	return distinctCreativeItems
}
