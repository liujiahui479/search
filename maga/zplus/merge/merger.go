package merge

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type Logic struct {
	*model.FrameMergeLogic
}

func NewLogic(name string, config map[string]string) *Logic {
	m := &Logic{}
	m.FrameMergeLogic = model.NewFrameMergeLogic(name, config)
	m.MergeFunc = m.merge

	return m
}

func (m *Logic) InitLogic(name string, config map[string]string) (any, error) {
	m.FrameMergeLogic = model.NewFrameMergeLogic(name, config)
	m.MergeFunc = m.merge
	return m, nil
}

func (m *Logic) merge(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	itemLists [][]*model.FrameItem,
) ([]*model.FrameItem, error) {
	commonItems := make([]*model.FrameItem, 0, maxItems)
	simRecallItems := make([]*model.FrameItem, 0, simItems)
	for _, itemList := range itemLists {
		tmpCommonItems, tmpSimRecallItems := m.mergeItemList(itemList)
		commonItems = append(commonItems, tmpCommonItems...)
		simRecallItems = append(simRecallItems, tmpSimRecallItems...)
	}

	return append(commonItems, simRecallItems...), nil
}

func (m *Logic) mergeItemList(itemList []*model.FrameItem) ([]*model.FrameItem, []*model.FrameItem) {
	if len(itemList) == 0 {
		return []*model.FrameItem{}, []*model.FrameItem{}
	}

	commonItems := make([]*model.FrameItem, 0, len(itemList))
	simRecallItems := make([]*model.FrameItem, 0, len(itemList))
	for _, item := range itemList {
		if bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora); bizItem.IsSimRecallType() {
			simRecallItems = append(simRecallItems, item)
		} else {
			commonItems = append(commonItems, item)
		}
	}

	return commonItems, simRecallItems
}
