package bottomproduct

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type BottomProductFilter struct {
	*filter.TelemetryFilter
}

func (c *BottomProductFilter) InitLogic(name string, config map[string]string) (any, error) {
	c.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	c.TelemetryFilterFunc = c.filter
	return c, nil
}

func (c *BottomProductFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if c.check(requestCtx, item) {
			result = append(result, item)
		}
	}

	return result, nil
}

func (c *BottomProductFilter) check(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	strategy := plutusContext.GetBottomFrequency(requestCtx.GetBizContext().ZoneID)
	return c.checkDeliverx(requestCtx, item, strategy.Common, strategy.Interval)
}

func (c *BottomProductFilter) checkDeliverx(requestCtx *model.FrameRequestContext, item *model.FrameItem, maxCount int, interval int) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	id := pandoraItem.IndexAd.GetProductUUID()
	deliverx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ProductUIDDeliverX[id]

	if len(deliverx) == 0 {
		return true
	}

	if len(deliverx) >= maxCount {
		return false
	}

	if interval > 0 && deliverx[len(deliverx)-1]+int64(interval) >= requestCtx.GetBizContext().Timestamp.Unix() {
		return false
	}

	return true
}
