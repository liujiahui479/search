package condition

import (
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
)

type trueChecker struct{}

func True() Checker {
	return &trueChecker{}
}

func (c *trueChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return true
}

type notChecker struct {
	checker Checker
}

func Not(checker Checker) Checker {
	return &notChecker{checker: checker}
}

func (c *notChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return !c.checker.NeedFilter(ctx, user, item)
}

type andChecker struct {
	checkers []Checker
}

func And(checkers ...Checker) Checker {
	return &andChecker{checkers: checkers}
}

func (c *andChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	for _, checker := range c.checkers {
		if !checker.NeedFilter(ctx, user, item) {
			return false
		}
	}
	return true
}

type orChecker struct {
	checkers []Checker
}

func Or(checkers ...Checker) Checker {
	return &orChecker{checkers: checkers}
}

func (c *orChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	for _, checker := range c.checkers {
		if checker.NeedFilter(ctx, user, item) {
			return true
		}
	}
	return false
}

type xorChecker struct {
	a, b Checker
}

func Xor(a, b Checker) Checker {
	return &xorChecker{a: a, b: b}
}

func (c *xorChecker) NeedFilter(ctx *modelContext.Context, user *modelUser.User, item *modelItem.Item) bool {
	return And(Or(c.a, c.b), Not(And(c.a, c.b))).NeedFilter(ctx, user, item)
}
