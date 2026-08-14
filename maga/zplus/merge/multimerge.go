package merge

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	multiMergeInitCap = 10000

	defaultMultiLimit = 7000

	statsdMergeAllRecall   = "maga.zplus.merge.allrecall.supplement.count"
	statsdMergeAfterSize   = "maga.zplus.merge.after.size"
	statsdMergeRecallCount = "maga.zplus.merge.recall.%s.count"
)

// @TYPE: merge
type MultiMerge struct {
	*model.FrameMergeLogic

	multiLimit int

	enableTargetSupplement bool
}

func NewMultiMerge(name string, config map[string]string) *MultiMerge {
	m := &MultiMerge{multiLimit: defaultMultiLimit}
	m.FrameMergeLogic = model.NewFrameMergeLogic(name, config)
	m.MergeFunc = m.merge
	return m
}

func (m *MultiMerge) InitLogic(name string, config map[string]string) (any, error) {
	m.FrameMergeLogic = model.NewFrameMergeLogic(name, config)
	m.MergeFunc = m.merge
	m.multiLimit = defaultMultiLimit
	return m, nil
}

func (m *MultiMerge) merge(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	itemLists [][]*model.FrameItem,
) ([]*model.FrameItem, error) {

	normalItems, targetItems := m.splitTargetItems(itemLists)

	result := m.mergeAndDedup(normalItems)

	if limited := m.applyUserValueLimit(user, result); limited != nil {
		result = limited
	}

	if m.enableTargetSupplement {
		result = m.supplementWithTarget(result, targetItems)
	}

	statsd.Gauge(statsdMergeAfterSize, float64(len(result)))
	recallCounts := make(map[zplusItem.RecallType]int, 16)
	for _, item := range result {
		rt := zplusItem.RecallType(item.GetCommonItem().RecallIndex())
		recallCounts[rt]++
	}
	for rt, cnt := range recallCounts {
		statsd.Gauge(fmt.Sprintf(statsdMergeRecallCount, rt.String()), float64(cnt))
	}

	return result, nil
}

func (m *MultiMerge) splitTargetItems(
	itemLists [][]*model.FrameItem,
) (normalItems []*model.FrameItem, targetItems []*model.FrameItem) {
	normalItems = make([]*model.FrameItem, 0, multiMergeInitCap)
	targetItems = make([]*model.FrameItem, 0, 1000)
	for _, list := range itemLists {
		for _, item := range list {
			if zplusItem.RecallType(item.GetCommonItem().RecallIndex()) == zplusItem.RecalltypeTag {
				targetItems = append(targetItems, item)
			} else {
				normalItems = append(normalItems, item)
			}
		}
	}
	return normalItems, targetItems
}

func (m *MultiMerge) mergeAndDedup(items []*model.FrameItem) []*model.FrameItem {
	result := make([]*model.FrameItem, 0, len(items))
	seen := make(map[model.FrameUniqueID]*model.FrameItem, len(items))

	for _, item := range items {
		biz := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		docID := biz.DocID

		if existing, ok := seen[docID]; ok {

			existingBiz := zplusItem.ZplusItem2(existing.GetBizItem().Pandora)
			existingBiz.GetRecall().Types = append(existingBiz.GetRecall().Types, biz.GetRecall().Types...)

			existingCommon := existing.GetCommonItem()
			currentMinType := zplusItem.MinRecallTypes(biz.GetRecall().Types)
			existingCommon.SetRecallIndex(int(zplusItem.MinRecallType(
				zplusItem.RecallType(existingCommon.RecallIndex()),
				currentMinType,
			)))
		} else {
			seen[docID] = item
			item.GetCommonItem().SetRecallIndex(int(zplusItem.MinRecallTypes(biz.GetRecall().Types)))
			result = append(result, item)
		}
	}

	return result
}

func (m *MultiMerge) applyUserValueLimit(user *model.FrameUser, items []*model.FrameItem) []*model.FrameItem {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser.Value == nil || bizUser.Value.UserValueLevel == nil {
		return nil
	}
	level := bizUser.Value.UserValueLevel
	if level.IsBase || level.MergeLimit == nil || *level.MergeLimit == 0 {
		return nil
	}
	if len(items) <= *level.MergeLimit {
		return nil
	}

	totalLen := len(items)
	rate := float64(*level.MergeLimit) / float64(totalLen)
	result := make([]*model.FrameItem, 0, *level.MergeLimit)
	for _, item := range items {
		if len(result) >= *level.MergeLimit {
			break
		}
		result = append(result, item)
	}
	_ = rate
	return result
}

func (m *MultiMerge) supplementWithTarget(items []*model.FrameItem, targetItems []*model.FrameItem) []*model.FrameItem {
	if len(items) >= m.multiLimit || len(targetItems) == 0 {
		return items
	}

	seen := make(map[model.FrameUniqueID]struct{}, len(items))
	for _, item := range items {
		biz := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		seen[biz.DocID] = struct{}{}
	}

	supplemented := 0
	for _, t := range targetItems {
		if len(items) >= m.multiLimit {
			break
		}
		tBiz := zplusItem.ZplusItem2(t.GetBizItem().Pandora)
		if _, ok := seen[tBiz.DocID]; ok {
			continue
		}
		items = append(items, t)
		seen[tBiz.DocID] = struct{}{}
		supplemented++
	}

	statsd.Count(statsdMergeAllRecall, int64(supplemented))
	return items
}
