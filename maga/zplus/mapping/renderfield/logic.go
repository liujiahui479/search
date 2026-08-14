package renderfield

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type Logic struct {
	*mapping.Paginator
}

func NewLogic(name string, config map[string]string) *Logic {
	logic := &Logic{
		Paginator: mapping.NewPaginator(name, config),
	}

	logic.Func = logic.Do
	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.Do
	return l, nil
}

func (l *Logic) Do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.GetBusiness().RenderedFields = &zplusItem.RenderedFields{}
		l.renderCtr(requestCtx, bizItem)
	}

	return items, nil
}

func (l *Logic) renderCtr(requestCtx *model.FrameRequestContext, item *zplusItem.Item) {
	item.GetBusiness().RenderedFields.Ctr = item.Prediction.Ctr
	if item.GetRanking().ECPM > 0 && item.GetBill().BidPrice > 0 && !item.GetBusiness().IsPlantTree {
		item.GetBusiness().RenderedFields.Ctr = item.GetRanking().ECPM / item.GetBill().BidPrice
	}
	if item.Prediction.Ctr > 0 {
		statsd.Gauge(fmt.Sprintf("zplus-engine.dynamic_title_relevance_boost.%s.ratio", "1"), item.GetBusiness().RenderedFields.Ctr/item.Prediction.Ctr)
	}
}
