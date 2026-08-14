package recall

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
)

type Logger struct {
	*model.FrameRecaller

	enabled bool

	name string

	ctxLogConfig string

	LogFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)
}

func newLogger(name string, config map[string]string) *Logger {
	res := &Logger{
		FrameRecaller: model.NewFrameRecaller(name, config),
		enabled:       os.Getenv("DEBUG") == "true",
		ctxLogConfig:  os.Getenv("ctx_log_config"),
		name:          name,
	}
	res.RecallFunc = res.logging
	return res
}

func (p *Logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	if !p.enabled || p.ctxLogConfig == "" {
		return p.LogFunc(ctx, requestCtx, user)
	}
	logger := ctxlog.NewCtxLogger(p.name, p.ctxLogConfig)
	if logger == nil {
		return p.LogFunc(ctx, requestCtx, user)
	}

	logger.CtxLogBefore(nil, requestCtx, user)
	items, err := p.LogFunc(ctx, requestCtx, user)
	logger.CtxLogAfter(items, requestCtx, user)

	return items, err
}
