package storefeature

import (
	"context"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

// @TYPE: feature_builder
type StoreContentFeature struct {
	ContentFeatureKV db.BatchKV[model.FrameUniqueID, *feature.ContentInfo] `inject:"contentFeatureCacheKV"`
}

func (s *StoreContentFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 {
		return nil
	}

	keys := make([]model.FrameUniqueID, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		keys = append(keys, model.FrameUniqueID{Id: bizItem.DocID.Id, DocType: bizItem.DocID.DocType})
	}

	features, err := s.ContentFeatureKV.Get(ctx, keys)
	if err != nil || len(features) == 0 {
		return nil
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if fi := features[bizItem.DocID]; fi != nil {
			bizItem.GetContent().GetFeatureInfo().ContentInfo = fi
		}
	}
	return nil
}
