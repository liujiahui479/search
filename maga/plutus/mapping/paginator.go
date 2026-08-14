package mapping

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Paginator struct {
	*Logger

	pageSize int

	Func func(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func NewPaginator(name string, config map[string]string) *Paginator {
	var size int
	if str, ok := config["pageSize"]; ok {
		if num, err := strconv.Atoi(str); err != nil {
			log.Errorf(context.Background(), "invalid pageSize: %s", str)
		} else {
			size = num
		}
	}

	res := &Paginator{
		Logger:   NewLogger(name, config),
		pageSize: size,
	}
	res.LogFunc = res.paginate
	return res
}

func (p *Paginator) paginate(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if p.pageSize <= 0 {
		return p.Func(ctx, ctx2, user, items)
	}

	errs := slices.PaginateWithRet(items, p.pageSize, func(ts []*model.FrameItem) []error {
		_, err := p.Func(ctx, ctx2, user, ts)
		return []error{err}
	})
	statsd.TimeInMilliseconds(fmt.Sprintf("paginator.logic.%s.page_size", p.name), float64(p.pageSize))

	return items, errors.Join(errs...)
}
