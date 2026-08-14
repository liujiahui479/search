package ordercvr

import (
	"context"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RecordOrderCvrLogic struct {
	*mapping.Paginator
	EcpcOrderCvrKV db.BatchKV[int64, float64] `inject:"ecpcOrderCvrKV"`
}

func NewRecordOrderCvrLogic(name string, config map[string]string, kv db.BatchKV[int64, float64]) *RecordOrderCvrLogic {
	res := &RecordOrderCvrLogic{
		Paginator:      mapping.NewPaginator(name, config),
		EcpcOrderCvrKV: kv,
	}
	res.Func = res.setOrderCVR
	return res
}

func (r *RecordOrderCvrLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.setOrderCVR
	return r, nil
}

//nolint:contextcheck
func (r *RecordOrderCvrLogic) setOrderCVR(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	kvs := make(map[int64]float64)
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		if bizItem.Promotion.EcpcStatus != 1 && bizItem.Prediction.OrderCvr == 0 {
			continue
		}
		kvs[item.GetBizItem().CreativeID] = bizItem.Prediction.OrderCvr
	}

	return items, r.EcpcOrderCvrKV.Set(ctx, kvs)
}
