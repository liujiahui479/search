package storefeature

import (
	"context"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

const defaultLastPageLimit = 6

// @TYPE: feature_builder
type StoreLastPageFeature struct {
	ContentFeatureKV db.BatchKV[model.FrameUniqueID, *feature.ContentInfo] `inject:"contentFeatureCacheKV"`
	Limit            int                                                   `config:"limit"`
}

func (s *StoreLastPageFeature) Load(_ context.Context, _ string, _ map[string]string) error {
	if s.Limit <= 0 {
		s.Limit = defaultLastPageLimit
	}
	return nil
}

func (s *StoreLastPageFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizCtx := zplusContext.ZplusContext3(requestCtx)
	if bizCtx == nil || len(bizCtx.LoadedQueue) == 0 {
		return nil
	}

	loadedQueue := bizCtx.LoadedQueue
	if len(loadedQueue) > s.Limit {
		loadedQueue = loadedQueue[:s.Limit]
	}

	keys := make([]model.FrameUniqueID, 0, len(loadedQueue))
	for _, c := range loadedQueue {
		if c == nil || c.DocID == nil {
			continue
		}
		keys = append(keys, model.FrameUniqueID{Id: c.DocID.Id, DocType: c.DocID.DocType})
	}
	if len(keys) == 0 {
		return nil
	}

	_, _ = s.ContentFeatureKV.Get(ctx, keys)

	return nil
}
