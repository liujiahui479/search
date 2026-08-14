package ordercvr

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type OrderCvrLogic struct {
	*mapping.Paginator

	EcpcOrderCvrKV db.BatchKV[int64, float64] `inject:"ecpcOrderCvrKV"`
}

func New(name string, config map[string]string, kv db.BatchKV[int64, float64]) *OrderCvrLogic {
	res := &OrderCvrLogic{
		Paginator:      mapping.NewPaginator(name, config),
		EcpcOrderCvrKV: kv,
	}
	res.Func = res.getOrderCVR
	return res
}

func (r *OrderCvrLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getOrderCVR
	return r, nil
}

func (r *OrderCvrLogic) getOrderCVR(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	keys := make([]int64, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		if bizItem.Promotion.EcpcStatus != 1 {
			continue
		}
		keys = append(keys, item.GetBizItem().CreativeID)
	}

	res, err := r.EcpcOrderCvrKV.Get(ctx, keys)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.Promotion.EcpcStatus != 1 {
			continue
		}
		key := item.GetBizItem().CreativeID
		if v, ok := res[key]; ok {
			bizItem.Prediction.HistoryOrderCvr = v
		}
	}
	return items, nil
}
