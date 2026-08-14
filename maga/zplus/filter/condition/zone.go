package condition

import (
	"slices"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

type zoneChecker struct {
	zoneID []int64
}

func NewZoneChecker(zoneID ...int64) *zoneChecker {
	return &zoneChecker{zoneID: zoneID}
}

func (c *zoneChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return slices.Contains(c.zoneID, ctx.ZoneID)
}
