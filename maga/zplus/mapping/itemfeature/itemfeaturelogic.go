package itemfeature

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ItemFeatureLogic struct {
	*mapping.Paginator

	ItemFeatureKV db.BatchKV[model.FrameUniqueID, *feature.ContentInfo] `inject:"contentFeatureBatchKV"`
}

func NewItemFeatureLogic(name string, config map[string]string, kv db.BatchKV[model.FrameUniqueID, *feature.ContentInfo]) *ItemFeatureLogic {
	res := &ItemFeatureLogic{
		Paginator:     mapping.NewPaginator(name, config),
		ItemFeatureKV: kv,
	}
	res.Func = res.getItemFeature
	return res
}

func (r *ItemFeatureLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getItemFeature
	return r, nil
}

func (r *ItemFeatureLogic) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	keys := make([]model.FrameUniqueID, 0, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		keys = append(keys, model.FrameUniqueID{
			Id:      bizItem.DocID.Id,
			DocType: bizItem.DocID.DocType,
		})
	}

	res, err := r.ItemFeatureKV.Get(ctx, keys)
	if err != nil {
		log.Info(ctx, "ItemFeatureLogic get feature failed")
		return items, err
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.GetContent().GetFeatureInfo().ContentInfo = res[bizItem.DocID]
	}

	return items, nil
}
