package itemstatisticsfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/itemstatisticsdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type ItemStatisticsFeatureLogic struct {
	*mapping.Paginator
	ItemStatisticsFeatureKV db.BatchKV[model.FrameUniqueID, map[string]int64] `inject:"itemStatisticsFeatureKV"`
}

func (r *ItemStatisticsFeatureLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.getItemStatisticsFeature
	return r, nil
}

func (r *ItemStatisticsFeatureLogic) getItemStatisticsFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	keys := make([]model.FrameUniqueID, 0, len(items))
	for _, item := range items {
		keys = append(keys, *item.GetCommonItem().GetUniqueId())
	}

	resMap, err := r.ItemStatisticsFeatureKV.Get(ctx, keys)
	if err != nil {
		log.Error(ctx, "ItemStatisticsFeatureLogic get feature failed")
		return items, err
	}

	for _, item := range items {
		statisticsData := resMap[*item.GetCommonItem().GetUniqueId()]
		if statisticsData != nil {
			itemstatisticsdb.SetStatisticsFeature(ctx, item, statisticsData)
		}
	}

	return items, nil
}
