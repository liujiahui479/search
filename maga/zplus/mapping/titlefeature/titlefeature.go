package titlefeature

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	set "github.com/deckarep/golang-set/v2"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/titlefeaturedb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type TitleFeatureLogic struct {
	*mapping.Paginator

	FeatureBatchKV db.BatchKV[string, *titlefeaturedb.Feature] `inject:"TitleFeatureBatchKV"`
}

func New(name string, config map[string]string, titleFeatureBatchKV db.BatchKV[string, *titlefeaturedb.Feature]) *TitleFeatureLogic {
	res := &TitleFeatureLogic{
		Paginator:      mapping.NewPaginator(name, config),
		FeatureBatchKV: titleFeatureBatchKV,
	}
	res.Func = res.fetch
	return res
}

func (r *TitleFeatureLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.fetch
	return r, nil
}

func (r *TitleFeatureLogic) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	titles := set.NewThreadUnsafeSetWithSize[string](len(items) * 4) //nolint:mnd // 预估平均每个item有4个标题
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		for _, title := range bizItem.Titles {
			titles.Add(title.Title)
		}
	}

	if titles.Cardinality() == 0 {
		return items, nil
	}

	features, err := r.FeatureBatchKV.Get(ctx, titles.ToSlice())
	if err != nil {
		log.Errorf(ctx, "get title feature: %v", err)
		return items, err
	}

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		for _, title := range bizItem.Titles {
			feature, ok := features[title.Title]
			if !ok {
				continue
			}

			title.BertEmbedding = feature.Embedding
			title.Segment = feature.Segment
		}
	}

	return items, nil
}
