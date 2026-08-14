package common

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
)

type Logger struct {
	name string

	enabled      bool
	ctxLogConfig string
}

func NewLogger(name string) *Logger {
	return &Logger{
		enabled:      os.Getenv("DEBUG") == "true",
		name:         name,
		ctxLogConfig: os.Getenv("ctx_log_config"),
	}
}

func (l *Logger) GenUserFunc(next func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error) func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	return func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

		if !l.enabled {
			return next(ctx, requestCtx, user)
		}

		if l.ctxLogConfig == "" {
			return next(ctx, requestCtx, user)
		}

		logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)
		if logger == nil {
			return next(ctx, requestCtx, user)
		}

		logger.CtxLogBefore(nil, requestCtx, user)
		logicErr := next(ctx, requestCtx, user)
		logger.CtxLogAfter(nil, requestCtx, user)

		return logicErr
	}
}
