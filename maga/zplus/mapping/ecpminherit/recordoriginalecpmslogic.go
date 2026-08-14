package ecpminherit

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RecordOriginalEcpmsLogic struct {
	*mapping.Paginator
	opts *options
}

func NewRecordOriginalEcpmsLogic(name string, config map[string]string, opts ...Option) *RecordOriginalEcpmsLogic {
	o := newOptions()
	for _, optFn := range opts {
		optFn(o)
	}
	logic := &RecordOriginalEcpmsLogic{
		Paginator: mapping.NewPaginator(name, config),
		opts:      o,
	}

	logic.Func = logic.do
	return logic
}

func (l *RecordOriginalEcpmsLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.do

	o := newOptions()
	WithGetNeedInheritItemsFunc(SearchGetNeedInheritItemsFunc)(o)
	l.opts = o
	return l, nil
}

func (l *RecordOriginalEcpmsLogic) do(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	var realItems []*model.FrameItem
	if l.opts.fn != nil {
		realItems = l.opts.fn(reqCtx, user, items)
	}

	ecpms := make([]float64, 0, len(realItems))
	for _, item := range realItems {
		ecpms = append(ecpms, zplusItem.ZplusItem3(item).GetRanking().ECPM)
	}
	zplusContext.ZplusContext3(reqCtx).Internal.OriginalEcpms = ecpms

	return items, nil
}
