package bid

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type FeedRankEcpmSort struct {
	*model.FrameSortLogic
}

func (l *FeedRankEcpmSort) InitLogic(name string, config map[string]string) (any, error) {
	l.FrameSortLogic = model.NewFrameSortLogic(name, config)
	l.SortFunc = l.bizSort
	return l, nil
}

func (l *FeedRankEcpmSort) bizSort(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	sort.SliceStable(items, func(i, j int) bool {
		left := zplusItem.ZplusItem3(items[i]).GetRanking().RankEcpm
		right := zplusItem.ZplusItem3(items[j]).GetRanking().RankEcpm
		return left > right
	})

	for idx, frameItem := range items {
		zplusItem.ZplusItem3(frameItem).GetRanking().EcpmIdx = idx + 1
	}
	return items, nil
}
