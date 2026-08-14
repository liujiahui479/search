package context

import "git.in.zhihu.com/ad-engine/tower/maga/model"

func ZplusContext2(pandora any) *Context {
	return pandora.(*Context)
}

func ZplusContext3(ctx *model.FrameRequestContext) *Context {
	return ZplusContext2(ctx.GetBizContext().Pandora)
}
