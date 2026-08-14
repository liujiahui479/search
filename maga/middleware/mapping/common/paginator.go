package common

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"golang.org/x/sync/errgroup"
)

type Paginator struct {
	name     string
	pageSize int
}

func NewPaginator(name string, config map[string]string) *Paginator {
	var size int
	if str, ok := config["pageSize"]; ok {
		if num, err := strconv.Atoi(str); err != nil {
			log.Errorf(context.Background(), "invalid pageSize for %s: %s", name, str)
		} else {
			size = num
		}
	}

	return &Paginator{
		name:     name,
		pageSize: size,
	}
}

func (p *Paginator) GenMappingFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

		if p.pageSize <= 0 {
			return next(ctx, requestCtx, user, items)
		}

		length := len(items)
		if length <= p.pageSize {
			return next(ctx, requestCtx, user, items)
		}

		page := length / p.pageSize
		if length%p.pageSize != 0 {
			page++
		}

		errs := make([]error, page)

		g, gCtx := errgroup.WithContext(ctx)

		for i := 0; i < page; i++ {
			i := i
			g.Go(func() error {
				defer func() {

					if r := recover(); r != nil {
						errs[i] = fmt.Errorf("panic in paginator goroutine %d: %v", i, r)
					}
				}()

				start := i * p.pageSize
				end := start + p.pageSize
				if end > length {
					end = length
				}

				err := next(gCtx, requestCtx, user, items[start:end])
				errs[i] = err
				return nil
			})
		}

		if err := g.Wait(); err != nil {

			return errors.Join(append(errs, err)...)
		}

		statsd.TimeInMilliseconds(fmt.Sprintf("tower.mapping.paginator.logic.%s.page_size", p.name), float64(p.pageSize))
		statsd.TimeInMilliseconds(fmt.Sprintf("tower.mapping.paginator.logic.%s.page_count", p.name), float64(page))

		return errors.Join(errs...)
	}
}
