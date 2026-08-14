package logger

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"

	"git.in.zhihu.com/ad-engine/turbo/reflect_log"

	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type ContextCache struct {
	commonContext  *reflect_log.ReflectCache
	bizContext     *reflect_log.ReflectCache
	zhiplusContext *reflect_log.ReflectCache
}

type UserCache struct {
	commonUser  *reflect_log.ReflectCache
	bizUser     *reflect_log.ReflectCache
	zhiplusUser *reflect_log.ReflectCache
}

type ItemCache struct {
	bizItem     *reflect_log.ReflectCache
	zhiplusItem *reflect_log.ReflectCache
}

func NewContextCache(requestCtx *model.FrameRequestContext) *ContextCache {
	return &ContextCache{
		commonContext:  reflect_log.NewReflectCache(requestCtx),
		bizContext:     reflect_log.NewReflectCache(requestCtx.GetBizContext()),
		zhiplusContext: reflect_log.NewReflectCache(zplusContext.ZplusContext3(requestCtx)),
	}
}

func NewUserCache(user *model.FrameUser) *UserCache {
	return &UserCache{
		commonUser:  reflect_log.NewReflectCache(user),
		bizUser:     reflect_log.NewReflectCache(user.GetBizUser()),
		zhiplusUser: reflect_log.NewReflectCache(zplusUser.ZplusUser3(user)),
	}
}

func NewItemCache(item *model.FrameItem) *ItemCache {
	return &ItemCache{
		bizItem:     reflect_log.NewReflectCache(item.GetBizItem()),
		zhiplusItem: reflect_log.NewReflectCache(zplusItem.ZplusItem3(item)),
	}
}

func NewBizItemCache(bizItem *modelItem.Item) *ItemCache {
	return &ItemCache{
		bizItem:     reflect_log.NewReflectCache(bizItem),
		zhiplusItem: reflect_log.NewReflectCache(zplusItem.ZplusItem2(bizItem.Pandora)),
	}
}

func ContextBuildInterface(c *ContextCache, fields map[string]map[string]string, logMsg map[string]interface{}) {
	c.commonContext.BuildValue(fields["commonContext"], logMsg)
	c.bizContext.BuildValue(fields["bizContext"], logMsg)
	c.zhiplusContext.BuildValue(fields["zhiplusContext"], logMsg)
}

func UserBuildInterface(u *UserCache, fields map[string]map[string]string, logMsg map[string]interface{}) {
	u.commonUser.BuildValue(fields["commonUser"], logMsg)
	u.bizUser.BuildValue(fields["bizUser"], logMsg)
	u.zhiplusUser.BuildValue(fields["zhiplusUser"], logMsg)
}

func ItemBuildInterface(i *ItemCache, fields map[string]map[string]string, logMsg map[string]interface{}) {
	i.bizItem.BuildValue(fields["bizItem"], logMsg)
	i.zhiplusItem.BuildValue(fields["zhiplusItem"], logMsg)
}

func ContextBuildString(c *ContextCache, fields map[string]map[string]string, logMsg map[string]string) {
	c.commonContext.BuildString(fields["commonContext"], logMsg)
	c.bizContext.BuildString(fields["bizContext"], logMsg)
	c.zhiplusContext.BuildString(fields["zhiplusContext"], logMsg)
}

func UserBuildString(u *UserCache, fields map[string]map[string]string, logMsg map[string]string) {
	u.commonUser.BuildString(fields["commonUser"], logMsg)
	u.bizUser.BuildString(fields["bizUser"], logMsg)
	u.zhiplusUser.BuildString(fields["zhiplusUser"], logMsg)
}

func ItemBuildString(i *ItemCache, fields map[string]map[string]string, logMsg map[string]string) {
	i.bizItem.BuildString(fields["bizItem"], logMsg)
	i.zhiplusItem.BuildString(fields["zhiplusItem"], logMsg)
}
