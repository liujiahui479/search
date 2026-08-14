package rankfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type RankFilter struct {
	*filter.TelemetryFilter
}

func NewRankFilter(name string, config map[string]string) *RankFilter {
	f := &RankFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *RankFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *RankFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

		if pandoraItem.HasPredictorResult || pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
			ret = append(ret, item)
		}
	}
	return ret, nil
}
