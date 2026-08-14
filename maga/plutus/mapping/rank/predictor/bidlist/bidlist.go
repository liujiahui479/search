package bidlist

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

// @TYPE: feature
type RecordBidList struct {
	*mapping.Paginator
}

func (p *RecordBidList) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.mark
	return p, nil
}

func (p *RecordBidList) mark(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	var predictorLen int64
	biddingList := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult {
			biddingList = append(biddingList, item)
			predictorLen++
		}
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).BiddingList = biddingList
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus.zone.%v.preditor.after_merge.len", requestCtx.GetBizContext().ZoneID), float64(predictorLen))
	return items, nil
}
