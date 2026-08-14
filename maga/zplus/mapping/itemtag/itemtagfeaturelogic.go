package itemtag

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ItemTagLogic struct {
	*mapping.Paginator

	ItemTagFeatureKV db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile] `inject:"contentTagBatchKV"`
}

func New(name string, config map[string]string, kv db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]) *ItemTagLogic {
	res := &ItemTagLogic{
		Paginator:        mapping.NewPaginator(name, config),
		ItemTagFeatureKV: kv,
	}
	res.Func = res.getItemFeature
	return res
}

func (r *ItemTagLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getItemFeature
	return r, nil
}

func (r *ItemTagLogic) getItemFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	keys := make([]model.FrameUniqueID, 0, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		keys = append(keys, model.FrameUniqueID{
			Id:      bizItem.DocID.Id,
			DocType: bizItem.DocID.DocType,
		})
	}

	res, err := r.ItemTagFeatureKV.Get(ctx, keys)
	if err != nil {
		log.Info(ctx, "ItemFeatureLogic get feature failed")
		return items, err
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.Content.TagProfile = res[bizItem.DocID]
	}

	return items, nil
}
