package questionfilter

import (
	"context"
	"slices"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type UniqueFilter struct {
	*filter.TelemetryFilter
}

func NewUniqueFilter(name string, config map[string]string) *UniqueFilter {
	f := &UniqueFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *UniqueFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *UniqueFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	sort.Sort(orderByQuestionIDAndECPMDesc(items))

	return slices.CompactFunc(items, func(i *model.FrameItem, j *model.FrameItem) bool {
		if zplusItem.ZplusItem2(i.GetBizItem().Pandora).Creative.QuestionID == 0 {
			return false
		}
		return zplusItem.ZplusItem2(i.GetBizItem().Pandora).Creative.QuestionID == zplusItem.ZplusItem2(j.GetBizItem().Pandora).Creative.QuestionID
	}), nil
}

type orderByQuestionIDAndECPMDesc []*model.FrameItem

func (s orderByQuestionIDAndECPMDesc) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

func (s orderByQuestionIDAndECPMDesc) Len() int {
	return len(s)
}

func (s orderByQuestionIDAndECPMDesc) Less(i, j int) bool {
	itemI, itemJ := zplusItem.ZplusItem2(s[i].GetBizItem().Pandora), zplusItem.ZplusItem2(s[j].GetBizItem().Pandora)
	if itemI.Creative.QuestionID != itemJ.Creative.QuestionID {
		return itemI.Creative.QuestionID < itemJ.Creative.QuestionID
	}
	return itemI.GetRanking().ECPM > itemJ.GetRanking().ECPM
}
