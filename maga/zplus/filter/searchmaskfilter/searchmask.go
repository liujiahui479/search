package searchmaskfilter

import (
	"context"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type SearchMaskLogic struct {
	*filter.TelemetryFilter
}

func NewSearchMaskLogic(name string, config map[string]string) *SearchMaskLogic {
	f := &SearchMaskLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *SearchMaskLogic) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *SearchMaskLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	res := make([]*model.FrameItem, 0, len(items))
	query := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.Query
	queryNoSpace := strings.ReplaceAll(query, " ", "")

	for _, item := range items {
		shouldAppend := true
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		maskWord := bizItem.Promotion.SearchMaskKeywords

		for _, word := range maskWord {

			if (word.MatchType == 1 && queryNoSpace == word.Keyword) ||
				(word.MatchType == 2 && strings.Contains(queryNoSpace, word.Keyword)) {
				shouldAppend = false
				break
			}
		}

		if shouldAppend {
			res = append(res, item)
		}
	}

	return res, nil
}
