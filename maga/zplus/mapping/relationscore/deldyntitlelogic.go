package relationscore

import (
	"context"
	"fmt"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/labclientdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	statsdSelected   = "zplus-search.cosine.rs.selected.count"
	statsdTitleCount = "zplus-search.cosine.rs.%s.title"
)

type DelDynTitleLogic struct {
	*mapping.Paginator
	LabApolloKey string `inject:"LabApolloKey"`

	LimitNumKV db.KV[zplusUser.AbID, int]
}

func NewDelDynTitleLogic(name string, config map[string]string, kv db.KV[zplusUser.AbID, int]) *DelDynTitleLogic {
	res := &DelDynTitleLogic{
		Paginator:  mapping.NewPaginator(name, config),
		LimitNumKV: kv,
	}
	res.Func = res.handle
	return res
}

func (l *DelDynTitleLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.handle
	l.LimitNumKV = genericdb.NewAbParamKV[int](l.LabApolloKey, labclientdb.New())
	return l, nil
}

func (l *DelDynTitleLogic) handle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	limitNum, err := l.LimitNumKV.Get(ctx, zplusUser.ZplusUser3(user).AbID)
	if err != nil {
		log.Errorf(ctx, "[DelDynTitleLogic] get delNum err: %+v", err)
		return items, nil
	}

	var originalTitleCount, afterTitleCount int
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		originalTitleCount += len(bizItem.Titles)
		if len(bizItem.Titles) <= limitNum {
			afterTitleCount += len(bizItem.Titles)
			continue
		}

		bizItem.Titles = l.delTitle(bizItem.Titles, limitNum)
		afterTitleCount += len(bizItem.Titles)
		statsd.Increment(statsdSelected)
	}

	statsd.TimeInMilliseconds(fmt.Sprintf(statsdTitleCount, "original"), float64(originalTitleCount))
	statsd.TimeInMilliseconds(fmt.Sprintf(statsdTitleCount, "after"), float64(afterTitleCount))
	return items, nil
}

func (l *DelDynTitleLogic) delTitle(titles []*zplusItem.Title, limitNum int) []*zplusItem.Title {
	slices.SortStableFunc(titles, func(a, b *zplusItem.Title) int {
		switch {
		case a.Relation.CosineRelationScore > b.Relation.CosineRelationScore:
			return -1
		case a.Relation.CosineRelationScore == b.Relation.CosineRelationScore:
			return 0
		default:
			return 1
		}
	})
	return titles[:limitNum]
}
