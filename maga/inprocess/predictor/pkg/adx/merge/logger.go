package merge

import (
	"context"
	"os"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Logger struct {
	*model.FrameMergeLogic

	enabled bool

	name string

	LogFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)
}

func NewLogger(name string, config map[string]string) *Logger {
	res := &Logger{
		FrameMergeLogic: model.NewFrameMergeLogic(name, config),
		enabled:         os.Getenv("DEBUG") == "true",
		name:            name,
	}
	res.MergeFunc = res.logging
	res.LogFunc = res.MergeFunc
	return res
}

func (p *Logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	if !p.enabled {
		return p.LogFunc(ctx, requestCtx, user, itemLists)
	}
	var sum string
	for _, itemList := range itemLists {
		sum += cast.ToString(len(itemList)) + ","
	}

	items, err := p.LogFunc(ctx, requestCtx, user, itemLists)
	log.Warnf(ctx, "[Debug] Reduce %s oriListLen: %d[%s], resItemLen: %d", p.name, len(itemLists), sum, len(items))
	return items, err
}
