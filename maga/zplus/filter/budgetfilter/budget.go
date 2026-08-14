package budgetfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type BudgetFilter struct {
	*filter.TelemetryFilter
}

func NewBudgetFilter(name string, config map[string]string) *BudgetFilter {
	f := &BudgetFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *BudgetFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *BudgetFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		if bizItem.Promotion.ServingLevel == promotion.XgFgQuit {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}
