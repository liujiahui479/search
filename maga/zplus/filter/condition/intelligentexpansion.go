package condition

import (
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type intelligentExpansionChecker struct{}

func NewIntelligentExpansionChecker() *intelligentExpansionChecker {
	return &intelligentExpansionChecker{}
}

func (c *intelligentExpansionChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return zplusItem.ZplusItem2(item.Pandora).Creative.IsOpenIntelligentExpansion()
}
