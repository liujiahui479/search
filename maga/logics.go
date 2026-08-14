package maga

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Load interface {
	Load(ctx context.Context, name string, config map[string]string) error
}

type User interface {
	ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error
}

type Recall interface {
	ProcessRecall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error)
}

type Merge interface {
	ProcessMerge(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error)
}

type Split interface {
	ProcessSplit(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([][]*model.FrameItem, error)
}

type Filter interface {
	ProcessFilter(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

type Mapping interface {
	ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error
}
