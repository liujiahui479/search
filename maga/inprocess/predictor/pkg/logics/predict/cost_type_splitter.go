package predict

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	costTypeView  = "view"
	costTypeClick = "click"
)

type CostTypeSplitter struct {
	*model.FrameFilterLogic
	costTypeGroup string
}

func NewCostTypeSplitter(name string, config map[string]string, costTypeGroup string) *CostTypeSplitter {
	l := &CostTypeSplitter{
		FrameFilterLogic: model.NewFrameFilterLogic(name, config),
		costTypeGroup:    costTypeGroup,
	}
	l.FilterFunc = l.split
	return l
}

func (c *CostTypeSplitter) split(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	newItems := make([]*model.FrameItem, 0, len(items))
	gf := util.GetGF(ctx, requestCtx)
	countMap := make(map[int32]int, 0)
	for _, item := range items {
		costType, _ := item.GetInt32(ctx, util.CostType)

		if c.costTypeGroup == costTypeView && (costType == util.BidTypeCPM || costType == util.BidTypeOCPM) {
			newItems = append(newItems, item)
		}

		if c.costTypeGroup == costTypeClick && IsOcpcOrCpc(costType) {
			newItems = append(newItems, item)
		}
		countMap[costType] += 1
	}
	gf.EachCount(int64(len(newItems)), "plutus-predictor.cost-type-splitter.%s", c.costTypeGroup)
	for costType, count := range countMap {
		gf.EachCount(int64(count), "plutus-predictor.count_by_cost_type.1.%d", costType)
	}
	return newItems, nil
}

func IsOcpcOrCpc(costType int32) bool {
	return costType == util.BidTypeCPC || costType == util.BidTypeOCPC
}
