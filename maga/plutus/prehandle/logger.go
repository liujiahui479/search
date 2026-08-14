package prehandle

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
)

type Logger struct {
	*model.FramePreparerLogic

	enabled bool

	name string

	ctxLogConfig string

	LogFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, error)
}

func NewLogger(name string, config map[string]string) *Logger {
	l := &Logger{
		FramePreparerLogic: model.NewFramePreparerLogic(name, config),
		enabled:            os.Getenv("DEBUG") == "true",
		ctxLogConfig:       os.Getenv("ctx_log_config"),
		name:               name,
	}
	l.FillUserFunc = l.logging
	return l
}

func (l *Logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, error) {

	if !l.enabled {
		return l.LogFunc(ctx, requestCtx, user)
	}
	if l.ctxLogConfig == "" {
		return l.LogFunc(ctx, requestCtx, user)
	}

	logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)
	if logger == nil {
		return l.LogFunc(ctx, requestCtx, user)
	}

	logger.CtxLogBefore(nil, requestCtx, user)
	validate, err := l.LogFunc(ctx, requestCtx, user)
	logger.CtxLogAfter(nil, requestCtx, user)

	return validate, err
}
