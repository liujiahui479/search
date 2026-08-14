package simplerecalllog

import (
	"context"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"

	"github.com/chenyanchen/db"
)

// @TYPE: fill
type SimpleRecallLog struct {
	*model.FrameMappingLogic
	TracingKV db.KV[string, *zplusContext.Tracing] `inject:"TracingKV"`
}

func (r *SimpleRecallLog) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	r.MappingFunc = r.do
	return r, nil
}

func (r *SimpleRecallLog) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	tracing := zplusContext.ZplusContext3(requestCtx).RecallLogTracing

	tracing.UseTime = strconv.FormatInt(time.Now().Unix(), 10)

	tracing.BidQueueLen = strconv.Itoa(len(items))

	asyncCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := r.TracingKV.Set(asyncCtx, tracing.RequestID, tracing); err != nil {
		return err
	}
	return nil
}
