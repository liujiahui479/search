package mapping

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type AuctionQueueRecorder struct {
	*telemetry

	config map[string]string

	RecordFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func NewAuctionQueueRecorder(name string, config map[string]string) *AuctionQueueRecorder {
	res := &AuctionQueueRecorder{
		telemetry: newTelemetry(name, config),
		config:    config,
	}
	res.telFunc = res.record
	return res
}

func (a *AuctionQueueRecorder) record(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if a.RecordFunc != nil {
		return a.RecordFunc(ctx, requestCtx, user, items)
	}

	return items, nil
}

func (a *AuctionQueueRecorder) SetRecordFunc(fn func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)) {
	a.RecordFunc = fn
}

func (a *AuctionQueueRecorder) GetConfig(key string) string {
	if value, exists := a.config[key]; exists {
		return value
	}
	return ""
}
