package mapping

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"golang.org/x/sync/errgroup"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Paginator struct {
	*logger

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
		logger:   newLogger(name, config),
		pageSize: size,
	}
	res.logFunc = res.paginate
	return res
}

func (p *Paginator) paginate(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if p.pageSize <= 0 {
		return p.Func(ctx, ctx2, user, items)
	}

	length := len(items)
	if length <= p.pageSize {
		return p.Func(ctx, ctx2, user, items)
	}

	page := length / p.pageSize
	if length%p.pageSize != 0 {
		page++
	}

	errs := make([]error, page)

	g, _ := errgroup.WithContext(ctx)

	for i := 0; i < page; i++ {
		i := i
		g.Go(func() error {
			defer func() {

				if r := recover(); r != nil {
					errs[i] = fmt.Errorf("panic in goroutine: %v", r)
				}
			}()

			start := i * p.pageSize
			end := start + p.pageSize
			if end > length {
				end = length
			}

			_, err := p.Func(ctx, ctx2, user, items[start:end])
			errs[i] = err
			return nil
		})
	}

	if err := g.Wait(); err != nil {

		return items, errors.Join(append(errs, err)...)
	}

	return items, errors.Join(errs...)
}
