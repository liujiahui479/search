package spuviewedfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	defaultSpuViewThreshold int64 = 2

	defaultProductNameThreshold int64 = 3
)

type SpuViewedFilter struct {
	*filter.TelemetryFilter
}

func NewSpuViewedFilter(name string, config map[string]string) *SpuViewedFilter {
	f := &SpuViewedFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *SpuViewedFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *SpuViewedFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser.HistoryData == nil {
		return items, nil
	}

	if len(bizUser.HistoryData.UserSpuViewCount) == 0 {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.shouldFilter(bizUser, zplusItem.ZplusItem3(item)) {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}

func (f *SpuViewedFilter) shouldFilter(bizUser *zplusUser.User, bizItem *zplusItem.Item) bool {
	spuIDs := bizItem.GetCreative().SpuIDs

	userSpuViewCount := bizUser.HistoryData.UserSpuViewCount
	for _, spuID := range spuIDs {
		if viewCount, ok := userSpuViewCount[spuID]; ok && viewCount >= defaultSpuViewThreshold {
			return true
		}
	}

	if len(spuIDs) == 0 {
		return f.isProductNameViewed(bizUser, bizItem)
	}

	return false
}

func (f *SpuViewedFilter) isProductNameViewed(bizUser *zplusUser.User, bizItem *zplusItem.Item) bool {
	productName := bizItem.GetPromotion().ProductName
	if productName == "" {
		return false
	}
	viewCount, ok := bizUser.HistoryData.UserViewedProductViewCount[productName]
	return ok && viewCount >= defaultProductNameThreshold
}
