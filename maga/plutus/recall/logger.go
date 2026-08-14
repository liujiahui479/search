package recall

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type Logger struct {
	*telemetry

	enabled bool

	name string

	ctxLogConfig string

	LogFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)
}

func NewLogger(name string, config map[string]string) *Logger {
	res := &Logger{
		telemetry:    newTelemetry(name, config),
		enabled:      os.Getenv("DEBUG") == "true",
		name:         name,
		ctxLogConfig: os.Getenv("ctx_log_config"),
	}
	res.telFunc = res.logging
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

type _Log struct {
	CpcBidFloor        float64
	CpmBidFloor        float64
	OCPCSecondBidFloor float64
	OCPMSecondBidFloor float64

	AdvertiserBlack   []int64
	UserType          int
	ProductIDBlack    map[int64]struct{}
	ProductUIDBlack   map[int64]struct{}
	IndustryBlack     map[int64]struct{}
	SupportTargetType map[string]struct{}

	ContextTopic []int64

	CpmThreshold float64
	RTAFreq      *plutusContext.RTAFrequency

	ProductClose      map[int64]int64
	CreativeClick     map[int64]int64
	ProductClick      map[int64]int64
	SupportTemplateID []int64
}
