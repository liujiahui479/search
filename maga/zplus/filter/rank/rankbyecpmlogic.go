package rank

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
)

type ByEcpmLogic struct {
	*filter.TelemetryFilter
}

func NewByEcpmLogic(name string, config map[string]string) *ByEcpmLogic {
	res := &ByEcpmLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	res.TelemetryFilterFunc = res.Filter
	return res
}

func (l *ByEcpmLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	l.TelemetryFilterFunc = l.Filter
	return l, nil
}

func (l *ByEcpmLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	plantTreeList, commonItemList := filter.SplitItemsByPlatTree(items)

	sort.Sort(filter.OrderByECPMDesc(commonItemList))
	return append(plantTreeList, commonItemList...), nil
}
