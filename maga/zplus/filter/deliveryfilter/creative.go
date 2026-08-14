package deliveryfilter

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	deliverXCreativeInterval = int64(30 * time.Minute / time.Second)
	deliverXProductInterval  = int64(10 * time.Minute / time.Second)
)

type CreativeDeliverXFilter struct{}

func (f *CreativeDeliverXFilter) ProcessFilter(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	bizCtx := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	if bizCtx == nil || bizCtx.Internal == nil {
		return items, nil
	}

	now := requestCtx.GetBizContext().Timestamp.Unix()
	if now <= 0 {
		now = time.Now().Unix()
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.shouldFilter(bizCtx.Internal, zplusItem.ZplusItem3(item), now) {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (f *CreativeDeliverXFilter) shouldFilter(internal *zplusContext.InternalData, item *zplusItem.Item, now int64) bool {
	if item == nil {
		return false
	}
	creativeTime := internal.DeliverXCreativeTime[item.GetCreative().CreativeID]
	if creativeTime > 0 && now >= creativeTime && now-creativeTime < deliverXCreativeInterval {
		return true
	}
	productID := item.GetPromotion().ProductID
	productTime := internal.DeliverXProductTime[productID]
	return productID > 0 && productTime > 0 && now >= productTime && now-productTime < deliverXProductInterval
}
