package searchfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type SearchWordFilter struct {
	*filter.TelemetryFilter
}

func NewSearchWordFilter(name string, config map[string]string) *SearchWordFilter {
	f := &SearchWordFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *SearchWordFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *SearchWordFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		val := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if val.Creative.SearchWordRecall == 1 && val.Creative.IsBuySearchKeyword == 1 && val.GetBusiness().SearchMatchKeyword == nil {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}
