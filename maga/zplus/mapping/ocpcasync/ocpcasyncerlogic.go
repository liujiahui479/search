package ocpcasync

import (
	"context"
	"math"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type OcpcAsyncerLogic struct {
	*mapping.Paginator
	RatioKV     db.KV[int64, float64] `inject:"repeatRatioKV"`
	MathMaxX    float64               `inject:"OcpcRepeatRatioMathMaxX"`
	MathMinX    float64               `inject:"OcpcRepeatRatioMathMinX"`
	MinBidPrice float64               `inject:"OcpcMinBidPrice"`
}

func NewOcpcAsyncerLogic(
	name string,
	config map[string]string,
	kv db.KV[int64, float64],
	mathMaxX, mathMinX, minBidPrice float64,
) *OcpcAsyncerLogic {
	asyncer := &OcpcAsyncerLogic{
		Paginator:   mapping.NewPaginator(name, config),
		RatioKV:     kv,
		MathMaxX:    mathMaxX,
		MathMinX:    mathMinX,
		MinBidPrice: minBidPrice,
	}
	asyncer.Func = asyncer.do
	return asyncer
}

func (oa *OcpcAsyncerLogic) InitLogic(name string, config map[string]string) (any, error) {
	oa.Paginator = mapping.NewPaginator(name, config)
	oa.Func = oa.do
	return oa, nil
}

func (oa *OcpcAsyncerLogic) do(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, itemList []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range itemList {

		bizItem := zplusItem.ZplusItem3(item)

		bill := bizItem.GetBill()
		if !bill.OcpcSecondStage {
			continue
		}

		bidPrice := bill.OcpcConvPirce * bizItem.Prediction.Cvr * bizItem.GetRanking().AlgFactor.OcpcBf

		repeatRatio, _ := oa.RatioKV.Get(ctx, item.GetBizItem().CreativeID)
		safeRepeatRatio := math.Max(oa.MathMaxX, math.Min(oa.MathMinX, repeatRatio))
		bidPrice *= safeRepeatRatio

		bidPrice = math.Max(bidPrice, oa.MinBidPrice)

		bill.OcpcBid = bidPrice
	}

	return itemList, nil
}
