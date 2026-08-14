package common

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	"os"
)

type Logger struct {
	enabled bool

	name string

	ctxLogConfig string
}

func NewLogger(name string) *Logger {
	l := &Logger{
		enabled:      os.Getenv("DEBUG") == "true",
		name:         name,
		ctxLogConfig: os.Getenv("ctx_log_config"),
	}
	return l
}

func (l Logger) GenFilterFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

		if !l.enabled {
			return next(ctx, requestCtx, user, items)
		}

		if l.ctxLogConfig == "" {
			return next(ctx, requestCtx, user, items)
		}

		logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)
		if logger == nil {
			return next(ctx, requestCtx, user, items)
		}
		logger.CtxLogBefore(items, requestCtx, user)
		result, err := next(ctx, requestCtx, user, items)
		logger.CtxLogAfter(result, requestCtx, user)
		return items, err
	}

}
