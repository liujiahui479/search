package itemtagfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"
)

type ItemTagFeatureLogic struct {
	*mapping.Paginator

	itemTagFeatureKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]
}

func New(name string, config map[string]string, itemTagFeatureKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]) *ItemTagFeatureLogic {
	res := &ItemTagFeatureLogic{
		Paginator:        mapping.NewPaginator(name, config),
		itemTagFeatureKV: itemTagFeatureKV,
	}
	res.Func = res.getItemFeature
	return res
}

func (r *ItemTagFeatureLogic) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	keys := make([]model.FrameUniqueID, 0, len(items))
	for _, item := range items {
		keys = append(keys, *item.GetCommonItem().GetUniqueId())
	}
	resMap, err := r.itemTagFeatureKV.Get(ctx, keys)
	if err != nil {
		log.Error(ctx, "ItemTagFeatureLogic get feature failed")
		return items, err
	}
	for _, item := range items {
		item.SetMap(ctx, plutusModel.TagFeature, resMap[*item.GetCommonItem().GetUniqueId()])
	}

	return items, nil
}
