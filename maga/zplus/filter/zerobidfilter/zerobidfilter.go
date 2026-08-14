package zerobidfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ZeroBidFilter struct {
	*filter.TelemetryFilter
}

func NewZeroBidFilter(name string, config map[string]string) *ZeroBidFilter {
	res := &ZeroBidFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	res.TelemetryFilterFunc = res.filter
	return res
}

func (f *ZeroBidFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.filter
	return f, nil
}

func (f *ZeroBidFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	newItems := make([]*model.FrameItem, 0, len(items))

	zeroBidIDs := make([]int64, 0)
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if bizItem.GetBill().BidPrice <= 0 {
			zeroBidIDs = append(zeroBidIDs, item.GetBizItem().CreativeID)
			stat(bizItem, requestCtx)
			continue
		}
		newItems = append(newItems, item)
	}

	if len(zeroBidIDs) > 0 {
		statsd.Count(fmt.Sprintf(statsdRankPriceZeroCount, "search"), int64(len(zeroBidIDs)))
	}
	return newItems, nil
}

func stat(bizItem *zplusItem.Item, requestCtx *model.FrameRequestContext) {
	if bizItem.GetBill().OcpcSecondStage {
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "ocpc_item"))
	} else {
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "cpc_item"))
		if bizItem.Promotion.SearchBidPrice <= 0 && bizItem.Promotion.BidPrice <= 0 {
			statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "pt_price_zero"))
		}
	}
	if bizItem.GetBill().SearchAdvertiseType == 3 { //nolint:mnd // 3 为暗投
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "dark_item"))
	}
	if bizItem.Promotion.SearchBidPrice <= 0 && bizItem.Promotion.BidPrice <= 0 {
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "sum_pt_price_zero"))
	}
	if bizItem.GetBusiness().SearchMatchKeyword != nil && bizItem.GetBusiness().SearchMatchKeyword.GetPrice() > 0 {
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "keyword_item"))
	}
	if bizItem.GetRanking().AlgFactor.Ecpc == 0 {
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "ecpc_zero"))
	}
	if b, ok := bizItem.Promotion.BidFactors[requestCtx.GetBizContext().ZoneID]; ok {
		if b.Factor == 0 {
			statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "factor_zero"))
		}
	}
	if bizItem.GetRanking().AlgFactor.WeightCoef == 0 {
		statsd.Increment(fmt.Sprintf(statsdRankPriceZeroCount, "weight_zero"))
	}
}

const statsdRankPriceZeroCount = "zplus_engine.rank.price.zero.%s.count"
