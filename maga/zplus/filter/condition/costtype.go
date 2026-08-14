package condition

import (
	"slices"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type costTypeChecker struct {
	costType []int8
}

func NewCostTypeChecker(costType ...int8) *costTypeChecker {
	return &costTypeChecker{costType: costType}
}

func (c *costTypeChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return slices.Contains(c.costType, zplusItem.ZplusItem2(item.Pandora).Promotion.GetCostTypeByZoneID(ctx.ZoneID))
}
