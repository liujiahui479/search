package ecpminherit

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type InheritLogic struct {
	*mapping.Paginator
	opts *options
}

func NewInheritLogic(
	name string,
	config map[string]string,
	opts ...Option,
) *InheritLogic {
	o := newOptions()
	for _, optFn := range opts {
		optFn(o)
	}
	logic := &InheritLogic{
		Paginator: mapping.NewPaginator(name, config),
		opts:      o,
	}

	logic.Func = logic.do
	return logic
}

func (l *InheritLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.do

	o := newOptions()
	WithGetNeedInheritItemsFunc(SearchGetNeedInheritItemsFunc)(o)
	l.opts = o
	return l, nil
}

func (l *InheritLogic) do(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	var realItems []*model.FrameItem
	if l.opts.fn != nil {
		realItems = l.opts.fn(reqCtx, user, items)
	}

	l.inheritEcpms(realItems, zplusContext.ZplusContext3(reqCtx).Internal.OriginalEcpms)

	return items, nil
}

func (l *InheritLogic) inheritEcpms(items []*model.FrameItem, originalEcpms []float64) {

	if len(items) > len(originalEcpms) {
		return
	}

	for idx, item := range items {
		zplusItem.ZplusItem3(item).GetRanking().ECPM = originalEcpms[idx]
	}
}
