package filter

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
)

type Logger struct {
	*model.FrameFilterLogic

	enabled bool

	name string

	ctxLogConfig string

	LogFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func NewLogger(name string, _config map[string]string) *Logger {
	l := &Logger{
		FrameFilterLogic: model.NewFrameFilterLogic(name, _config),
		enabled:          os.Getenv("DEBUG") == "true",
		ctxLogConfig:     os.Getenv("ctx_log_config"),
		name:             name,
	}
	l.FilterFunc = l.logging
	return l
}

func (l *Logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !l.enabled {
		return l.LogFunc(ctx, requestCtx, user, items)
	}

	if l.ctxLogConfig == "" {
		return l.LogFunc(ctx, requestCtx, user, items)
	}
	logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)

	if logger == nil {
		return l.LogFunc(ctx, requestCtx, user, items)
	}
	logger.CtxLogBefore(items, requestCtx, user)
	result, logicErr := l.LogFunc(ctx, requestCtx, user, items)
	logger.CtxLogAfter(result, requestCtx, user)

	return result, logicErr
}
