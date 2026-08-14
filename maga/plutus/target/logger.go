package target

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
)

type Logger struct {
	*telemetry

	enabled bool

	name string

	ctxLogConfig string

	LogFunc func(
		ctx context.Context,
		ctx2 *model.FrameRequestContext,
		user *model.FrameUser,
	) error
}

func NewLogger(name string, config map[string]string) *Logger {
	res := &Logger{
		telemetry:    newTelemetry(name, config),
		enabled:      os.Getenv("DEBUG") == "true",
		ctxLogConfig: os.Getenv("ctx_log_config"),
		name:         name,
	}
	res.telFunc = res.logging
	return res
}

func (p *Logger) logging(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) error {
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
	logicErr := p.LogFunc(ctx, requestCtx, user)
	logger.CtxLogAfter(nil, requestCtx, user)

	return logicErr
}
