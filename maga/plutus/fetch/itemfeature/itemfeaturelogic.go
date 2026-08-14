package itemfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"
)

type ItemZfeatureLogic struct {
	*mapping.Paginator

	itemFeatureKV db.BatchKV[model.FrameUniqueID, *feature.ContentInfo]
}

func NewItemFeatureLogic(name string, config map[string]string, kv db.BatchKV[model.FrameUniqueID, *feature.ContentInfo]) *ItemZfeatureLogic {
	res := &ItemZfeatureLogic{
		Paginator:     mapping.NewPaginator(name, config),
		itemFeatureKV: kv,
	}
	res.Func = res.getItemZfeature
	return res
}

func (r *ItemZfeatureLogic) getItemZfeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	keys := make([]model.FrameUniqueID, 0, len(items))
	for _, item := range items {
		keys = append(keys, *item.GetCommonItem().GetUniqueId())
	}

	res, err := r.itemFeatureKV.Get(ctx, keys)
	if err != nil {
		log.Error(ctx, "ItemZfeatureLogic get feature failed")
		return items, err
	}

	for _, item := range items {
		item.SetMap(ctx, plutusModel.Feature, res[*item.GetCommonItem().GetUniqueId()])
	}
	return items, nil
}
