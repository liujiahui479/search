package bidfilter

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type NatureBidLogic struct {
	*filter.TelemetryFilter
}

func NewBidNatureLogic(name string, config map[string]string) *NatureBidLogic {
	l := &NatureBidLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	l.FilterFunc = l.bid
	return l
}

func (r *NatureBidLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	r.FilterFunc = r.bid
	return r, nil
}

func (r *NatureBidLogic) bid(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		bidPrice := max(bizItem.Promotion.SearchBidPrice, bizItem.Promotion.BidPrice)

		var base float64 = 100
		if b, ok := bizItem.Promotion.BidFactors[zoneID]; ok {
			bidPrice = float64(b.Factor) * bidPrice / base
		}

		ecpm := bidPrice * bizItem.Prediction.Ctr
		bizItem.GetRanking().ECPM = ecpm
		bizItem.GetBill().BidPrice = bidPrice
	}

	sort.SliceStable(items, func(i, j int) bool {
		return zplusItem.ZplusItem2(items[i].GetBizItem().Pandora).GetRanking().ECPM > zplusItem.ZplusItem2(items[j].GetBizItem().Pandora).GetRanking().ECPM
	})

	return items, nil
}
