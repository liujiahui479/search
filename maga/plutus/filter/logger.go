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
	result, err := l.LogFunc(ctx, requestCtx, user, items)
	logger.CtxLogAfter(result, requestCtx, user)
	return result, err
}

type _log struct {
	AdID       int64
	CreativeID int64
}

type orderByID []*_log

func (s orderByID) Len() int { return len(s) }

func (s orderByID) Less(i, j int) bool {
	itemI, itemJ := s[i], s[j]
	return itemI.CreativeID < itemJ.CreativeID
}

func (s orderByID) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
