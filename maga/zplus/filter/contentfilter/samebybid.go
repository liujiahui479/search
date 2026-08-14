package contentfilter

import (
	"context"
	"slices"
	"sort"

	api "git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type SameContentByBidFilter struct {
	*filter.TelemetryFilter
}

func NewSameContentByBidFilter(name string, config map[string]string) *SameContentByBidFilter {
	f := &SameContentByBidFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *SameContentByBidFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *SameContentByBidFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	noChecks := make([]*model.FrameItem, 0, len(items))

	checks := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {

		if zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion.OcpxType != int8(api.OcpxType_OcpxTypeUnKnown) {
			noChecks = append(noChecks, item)
			continue
		}
		checks = append(checks, item)
	}

	sort.Sort(orderByContentIDAndBidPrice{
		zoneID: requestCtx.GetBizContext().ZoneID,
		items:  checks,
	})

	filtered := slices.CompactFunc(checks, func(a *model.FrameItem, b *model.FrameItem) bool {
		return zplusItem.ZplusItem2(a.GetBizItem().Pandora).Creative.ContentID == zplusItem.ZplusItem2(b.GetBizItem().Pandora).Creative.ContentID
	})

	return append(noChecks, filtered...), nil
}

type orderByContentIDAndBidPrice struct {
	zoneID int64
	items  []*model.FrameItem
}

func (s orderByContentIDAndBidPrice) Len() int { return len(s.items) }

const coefficient = 100

func (s orderByContentIDAndBidPrice) Less(i, j int) bool {
	itemI, itemJ := zplusItem.ZplusItem2(s.items[i].GetBizItem().Pandora), zplusItem.ZplusItem2(s.items[j].GetBizItem().Pandora)

	creativeI, creativeJ := itemI.Creative, itemJ.Creative
	if creativeI.ContentID != creativeJ.ContentID {
		return creativeI.ContentID < creativeJ.ContentID
	}

	bidPriceI, bidPriceJ := itemI.Promotion.BidPrice, itemJ.Promotion.BidPrice

	if factor, ok := itemI.Promotion.BidFactors[s.zoneID]; ok {
		bidPriceI = itemI.Promotion.BidPrice * float64(factor.Factor) / coefficient
	}

	if factor, ok := itemJ.Promotion.BidFactors[s.zoneID]; ok {
		bidPriceJ = itemJ.Promotion.BidPrice * float64(factor.Factor) / coefficient
	}

	return bidPriceI > bidPriceJ
}

func (s orderByContentIDAndBidPrice) Swap(i, j int) {
	s.items[i], s.items[j] = s.items[j], s.items[i]
}
