package embeddingfeature

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type Fetcher struct {
	*mapping.Paginator

	ZplusSearchItemKV db.BatchKV[model.FrameUniqueID, *content.ZplusSearchItem] `inject:"zplusSearchItemKV"`
}

func NewFetcher(
	name string,
	config map[string]string,
	kv db.BatchKV[model.FrameUniqueID, *content.ZplusSearchItem],
) *Fetcher {
	l := &Fetcher{
		Paginator:         mapping.NewPaginator(name, config),
		ZplusSearchItemKV: kv,
	}
	l.BizNodeType = "fetch"
	l.Func = l.process
	return l
}

func (f *Fetcher) InitLogic(name string, config map[string]string) (any, error) {
	f.Paginator = mapping.NewPaginator(name, config)
	f.Func = f.process

	f.BizNodeType = "fetch"
	return f, nil
}

func (f *Fetcher) process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	ids := make([]model.FrameUniqueID, 0, len(items))
	for _, item := range items {
		ids = append(ids, zplusItem.ZplusItem3(item).DocID)
	}

	itemFeatures, err := f.ZplusSearchItemKV.Get(ctx, ids)
	if err != nil {
		log.Errorf(ctx, "[EmbFeatureErr] err: %+v", err)
		return items, nil
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.Content.EmbeddingFeature = &content.ZplusSearchItem{}
		feature, ok := itemFeatures[bizItem.DocID]
		if !ok {
			continue
		}
		bizItem.Content.EmbeddingFeature = feature
	}
	return items, nil
}
