package merge

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
)

type Logger struct {
	*model.FrameMergeLogic

	enabled bool

	name string

	ctxLogConfig string

	LogFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)
}

func NewLogger(name string, config map[string]string) *Logger {
	res := &Logger{
		FrameMergeLogic: model.NewFrameMergeLogic(name, config),
		enabled:         os.Getenv("DEBUG") == "true",
		name:            name,
		ctxLogConfig:    os.Getenv("ctx_log_config"),
	}
	res.MergeFunc = res.logging
	res.LogFunc = res.MergeFunc
	return res
}

func (p *Logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	if !p.enabled {
		return p.LogFunc(ctx, requestCtx, user, itemLists)
	}
	if p.ctxLogConfig == "" {
		return p.LogFunc(ctx, requestCtx, user, itemLists)
	}
	logger := ctxlog.NewCtxLogger(p.name, p.ctxLogConfig)
	if logger == nil {
		return p.LogFunc(ctx, requestCtx, user, itemLists)
	}
	logger.CtxLogBefore(nil, requestCtx, user)
	result, err := p.LogFunc(ctx, requestCtx, user, itemLists)
	logger.CtxLogAfter(result, requestCtx, user)
	return result, err
}
