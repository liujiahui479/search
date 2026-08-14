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

func NewLogger(name string, config map[string]string) *Logger {
	res := &Logger{
		FrameRecaller: model.NewFrameRecaller(name, config),
		enabled:       os.Getenv("DEBUG") == "true",
		name:          name,
		ctxLogConfig:  os.Getenv("ctx_log_config"),
	}
	res.RecallFunc = res.logging
	return res
}

func (p *Logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	if !p.enabled {
		return p.LogFunc(ctx, requestCtx, user)
	}

	if p.ctxLogConfig == "" {
		return p.LogFunc(ctx, requestCtx, user)
	}

	logger := ctxlog.NewCtxLogger(p.name, p.ctxLogConfig)
	if logger == nil {
		return p.LogFunc(ctx, requestCtx, user)
	}

	logger.CtxLogBefore(nil, requestCtx, user)
	result, logicErr := p.LogFunc(ctx, requestCtx, user)
	logger.CtxLogAfter(result, requestCtx, user)

	return result, logicErr
}
