package empty

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Logic struct {
	*model.FrameUserLogic
}

func NewLogic(name string,
	config map[string]string,
) *Logic {
	logic := &Logic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
	}
	logic.UserFunc = logic.userFunc
	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.FrameUserLogic = model.NewFrameUserLogic(name, config)
	l.UserFunc = l.userFunc
	return l, nil
}

func (l *Logic) userFunc(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	bizCtx := requestCtx.GetBizContext()
	requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_zhi_rel"] = bizCtx.Headers["sb_zhi_rel"]
	return nil
}
