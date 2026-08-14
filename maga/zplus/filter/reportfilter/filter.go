package reportfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type ReportFilter struct {
	*filter.TelemetryFilter
}

func NewReportFilter(name string, config map[string]string) *ReportFilter {
	f := &ReportFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ReportFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *ReportFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	reportedIndustries := zplusUser.ZplusUser2(user.GetBizUser().Pandora).HistoryData.ReportedIndustries

	if len(reportedIndustries) == 0 {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		promotion := zplusItem.ZplusItem2(item.GetBizItem().Pandora).Promotion
		if slices.Contains(reportedIndustries, promotion.IndustryID) {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}
