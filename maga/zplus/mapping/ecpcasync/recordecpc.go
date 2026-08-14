package ecpcasync

import (
	"context"
	"time"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RecordECPCLogic struct {
	*mapping.Paginator
	orderCvrKV db.KV[int64, float64]
}

func NewRecordECPCLogic(name string, config map[string]string, orderCvrKV db.KV[int64, float64]) *RecordECPCLogic {
	res := &RecordECPCLogic{
		Paginator:  mapping.NewPaginator(name, config),
		orderCvrKV: orderCvrKV,
	}
	res.Func = res.recordECPC
	return res
}

//nolint:contextcheck,mnd
func (r *RecordECPCLogic) recordECPC(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	newCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		if bizItem.ProductType == 0 && bizItem.Promotion.EcpcStatus == 1 && bizItem.Prediction.DeepCvr > 0 {
			err := r.orderCvrKV.Set(newCtx, bizItem.DocID.Id, bizItem.Prediction.DeepCvr)
			if err != nil {
				return items, err
			}
		}
	}
	return items, nil
}
