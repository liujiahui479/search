package rank

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ByPreEcpmLogic struct {
	*filter.TelemetryFilter
}

func NewByPreEcpmLogic(name string, config map[string]string) *ByPreEcpmLogic {
	res := &ByPreEcpmLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	res.TelemetryFilterFunc = res.Filter
	return res
}

func (l *ByPreEcpmLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	l.TelemetryFilterFunc = l.Filter
	return l, nil
}

func (l *ByPreEcpmLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	sort.Sort(OrderByPreECPM(items))
	return items, nil
}

type OrderByPreECPM []*model.FrameItem

func (s OrderByPreECPM) Len() int {
	return len(s)
}

func (s OrderByPreECPM) Less(i, j int) bool {
	return zplusItem.ZplusItem2(s[i].GetBizItem().Pandora).GetRanking().PrerankEcpm > zplusItem.ZplusItem2(s[j].GetBizItem().Pandora).GetRanking().PrerankEcpm
}

func (s OrderByPreECPM) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
