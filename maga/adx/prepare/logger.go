package prepare

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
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
	if !l.enabled || l.ctxLogConfig == "" {
		return l.LogFunc(ctx, requestCtx, user)
	}
	logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)
	if logger == nil {
		return l.LogFunc(ctx, requestCtx, user)
	}
	logger.CtxLogBefore(nil, requestCtx, user)
	result, err := l.LogFunc(ctx, requestCtx, user)
	logger.CtxLogAfter(nil, requestCtx, user)

	return result, err
}
