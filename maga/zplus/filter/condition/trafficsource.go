package condition

import (
	"slices"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type trafficSourceChecker struct {
	trafficSource []int8
}

func NewTrafficSourceChecker(trafficSource ...int8) *trafficSourceChecker {
	return &trafficSourceChecker{trafficSource: trafficSource}
}

func (c *trafficSourceChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return slices.Contains(c.trafficSource, zplusItem.ZplusItem2(item.Pandora).Promotion.TrafficSource)
}
