package demologics

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
)

type DemoFill struct {
	*mapping.Logger

	DemoConfig int `inject:"demoConfig"`
}

func (p *DemoFill) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = mapping.NewLogger(name, config)
	p.LogFunc = p.fill
	p.SetNeedSignal(true)
	return p, nil
}

func (p *DemoFill) fill(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {

	fmt.Println("DemoFill fill")
	fmt.Println("DemoConfig:", p.DemoConfig)

	return items, nil
}
