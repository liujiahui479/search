package firstbrushcache

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type FirstBrushCacheLogic struct {
	*mapping.Paginator
	CacheExp time.Duration `inject:"cacheExpire"`
	Rdb      redis.Client  `inject:"firstBrushCacheRedis"`
}

func NewFirstBrushLogic(name string, config map[string]string, rdb redis.Client, cacheExp time.Duration) *FirstBrushCacheLogic {
	l := &FirstBrushCacheLogic{
		Paginator: mapping.NewPaginator(name, config),
		Rdb:       rdb,
		CacheExp:  cacheExp,
	}
	l.Func = l.process
	return l
}

func (r *FirstBrushCacheLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.process
	return r, nil
}

//nolint:contextcheck
func (r *FirstBrushCacheLogic) process(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	zaRequestID := requestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID]
	if zaRequestID == "" {
		log.Error(ctx, "FirstBrushCacheLogic.process", "zaRequestID is empty")
		return items, nil
	}

	key := fmt.Sprintf("v2:%s:%d", zaRequestID, user.MemberId())

	cacheItems := make([]*modelItem.Item, 0, len(items))
	for _, item := range items {
		bizItem := item.GetBizItem()
		cacheItems = append(cacheItems, tidyItem(bizItem))
	}

	bytes, err := json.Marshal(cacheItems)
	if err != nil {
		return items, err
	}
	_, err = r.Rdb.Set(ctx, key, bytes, r.CacheExp).Result()
	if err != nil {
		return items, err
	}

	return items, nil
}

func tidyItem(item *modelItem.Item) *modelItem.Item {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	return &modelItem.Item{
		CreativeID: item.CreativeID,
		UserID:     item.UserID,
		Pandora: &zplusItem.Item{
			DocID: bizItem.DocID,
			Recall: &zplusItem.RecallSet{
				Types: bizItem.GetRecall().Types,
			},
			Bill:          bizItem.GetBill(),
			OriginalTitle: bizItem.OriginalTitle,
			Title:         bizItem.Title,
			Business: &zplusItem.BusinessData{
				MatchedWildcardTitle: bizItem.GetBusiness().MatchedWildcardTitle,
				SearchMatchKeyword:   bizItem.GetBusiness().SearchMatchKeyword,
				MatchCrowds:          bizItem.GetBusiness().MatchCrowds,
				ImageStyle:           bizItem.GetBusiness().ImageStyle,
				IsPlantTree:          bizItem.GetBusiness().IsPlantTree,
				SessionID:            bizItem.GetBusiness().SessionID,
			},
			Ranking: &zplusItem.RankingData{
				ECPM:        bizItem.GetRanking().ECPM,
				PremiumECPM: bizItem.GetRanking().PremiumECPM,
				AlgFactor:   bizItem.GetRanking().AlgFactor,
			},
			Prediction: zplusItem.Prediction{
				HistoryPDvr:     bizItem.Prediction.HistoryPDvr,
				HistoryOrderCvr: bizItem.Prediction.HistoryOrderCvr,
			},
			CostType:    bizItem.CostType,
			ProductType: bizItem.ProductType,
			Promotion:   bizItem.Promotion,
			Creative:    bizItem.Creative,
			Content: &zplusItem.ContentData{
				Level: bizItem.Content.GetLevel(),
				Tags:  bizItem.Content.GetTags(),
			},
		}}
}
