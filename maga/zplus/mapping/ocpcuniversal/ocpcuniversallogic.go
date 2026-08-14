package ocpcuniversal

import (
	"context"
	"errors"

	bussinessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type Logic struct {
	*mapping.Paginator
	CreativeCostKV db.KV[int64, float64] `inject:"creativeOcpcCostKV"`
}

func NewLogic(name string, config map[string]string, kv db.KV[int64, float64]) *Logic {
	logic := &Logic{
		Paginator:      mapping.NewPaginator(name, config),
		CreativeCostKV: kv,
	}
	logic.Func = logic.do

	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.do

	return l, nil
}

func (l *Logic) do(ctx context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bill := bizItem.GetBill()
		bill.EnableSearchUniversalOcpc = l.markEnableSearchUniversalOcpc(ctx, item)
		bill.OcpcCostType = getCpsCostType(bizItem)

		switch {
		case bill.EnableSearchUniversalOcpc:
			bill.OcpcSecondStage = true
			bill.OcpcConvPirce = bizItem.Promotion.OcpxPrice
		case IsOCPCLight(bizItem):
			bill.OcpcSecondStage = true
			bill.OcpcConvPirce = bizItem.Promotion.SearchOcpxPrice
		}
	}

	return items, nil
}

func (l *Logic) markEnableSearchUniversalOcpc(ctx context.Context, item *model.FrameItem) bool {
	bizItem := zplusItem.ZplusItem3(item)
	if !bizItem.Promotion.IsSearchUniversalAdvertising() {
		return false
	}

	costProp, err := l.CreativeCostKV.Get(ctx, item.GetBizItem().CreativeID)
	if errors.Is(err, db.ErrNotFound) || costProp > maxCostProp {
		return false
	}

	return true
}

func getCpsCostType(v *zplusItem.Item) int8 {
	var costType int8 = 0
	if v.GetBill().EnableSearchUniversalOcpc {
		costType = 2
	} else if !v.GetBill().EnableSearchUniversalOcpc && v.Promotion.SearchCostType == promotion.CostTypeOCPX {
		costType = 1
	}
	return costType
}

func IsOCPCLight(item *zplusItem.Item) bool {

	if item.Promotion.IsSearchOcpcSecond() && item.Promotion.SearchOcpxGoal == int64(bussinessAd.OcpxGoalEnum_PLUGIN_CLICK) {
		return true
	}
	return false
}
