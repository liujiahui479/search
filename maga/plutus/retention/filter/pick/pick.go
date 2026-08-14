package pick

import (
	"context"
	"fmt"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const retentionBucket = "plutus-adserver-service.retention.uuid.%d.%s.count"

type RetentionPick struct{}

func (rp *RetentionPick) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	marked := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark {
			marked = append(marked, item)
		}
	}
	if len(marked) == 0 {
		return items, nil
	}
	picked := marked[rand.Intn(len(marked))]
	pandoraItem := plutusItem.PlutusItem(picked.GetBizItem().Pandora)
	pandoraItem.EcpmScore = 10000
	pandoraItem.RankFactor.Retention = 10000
	statsd.Increment(fmt.Sprintf(retentionBucket, plutusItem.PlutusItem(picked.GetBizItem().Pandora).IndexAd.GetProductUUID(), "picked"))
	return []*model.FrameItem{picked}, nil
}
