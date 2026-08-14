package condition

import (
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

type Checker interface {
	NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool
}
