package allrecall

import (
	"context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/recalldeliverdb"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

// @TYPE: recall
type AllRecallLogic struct {
	*recall.Logger

	IndexLoader   *indexdb.IndexLoader `inject:"indexLoader"`
	Rdb           redis.Client         `inject:"redis"`
	RecallTypeInt int                  `inject:"recallType"`

	cache       *recalldeliverdb.RecallDeliverCache
	redisLoader *recalldeliverdb.RedisLoader
}

func (l *AllRecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.Logger = recall.NewLogger(name, config)
	l.LogFunc = l.realRecall

	l.cache = recalldeliverdb.NewRecallDeliverCache()
	l.redisLoader = recalldeliverdb.NewRedisLoader(l.cache, l.IndexLoader.GetAllCreativeIds)
	l.redisLoader.Rdb = l.Rdb

	ctx := context.Background()

	l.redisLoader.ReloadAll(ctx)

	go l.redisLoader.Start(ctx)

	consumer, err := recalldeliverdb.NewKafkaConsumer(ctx, l.cache)
	if err != nil {
		log.Errorf(ctx, "[AllRecallLogic] kafka consumer init fail: %v", err)
	} else {
		go consumer.Receive(ctx)
	}

	return l, nil
}

func (l *AllRecallLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, frameUser *model.FrameUser) ([]*model.FrameItem, error) {
	targeting := l.buildTargeting(requestCtx, frameUser)
	cts := l.IndexLoader.SearchTargeting(targeting)
	if len(cts) == 0 {
		return nil, nil
	}

	cpsv2 := l.IndexLoader.GetAllCreatives()

	items := l.fillTargetItems(frameUser, cts, cpsv2, l.cache)

	items = l.truncateV2(items, recallLevelMaxTruncateNum)

	return l.buildFrameItems(requestCtx, items), nil
}

func (l *AllRecallLogic) buildFrameItems(requestCtx *model.FrameRequestContext, items []*TargetItem) []*model.FrameItem {
	frameItems := make([]*model.FrameItem, 0, len(items))
	seen := make(map[model.FrameUniqueID]struct{}, len(items))

	for _, t := range items {
		if t == nil {
			continue
		}
		if _, dup := seen[t.UniqueID]; dup {
			continue
		}
		seen[t.UniqueID] = struct{}{}

		zagItem := model.NewFrameItemData(requestCtx)
		commonItem := zagItem.GetCommonItem()
		commonItem.SetRecallIndex(int(zplusItem.RecalltypeAllrecall))
		commonItem.SetRecallGroup(zplusItem.RecalltypeAllrecall.String())
		commonItem.SetId(&content.DocIdentity{
			DocType: t.UniqueID.DocType,
			Id:      t.UniqueID.Id,
		})

		bizItem := &modelItem.Item{
			CreativeID: t.Creative.CreativeID,
			UserID:     t.Promotion.AdvertiserID,
			Pandora: &zplusItem.Item{
				DocID: t.UniqueID,
				Recall: &zplusItem.RecallSet{
					Types:                   []zplusItem.RecallType{zplusItem.RecalltypeAllrecall},
					Level:                   t.RecallLevel,
					DeliverRatio:            t.RecallDeliverRatio,
					PreciseRankDeliverRatio: t.PreciseRankDeliverRatio,
				},
				Prediction:   zplusItem.Prediction{},
				Bill:         &zplusItem.Billing{},
				Ranking:      &zplusItem.RankingData{AlgFactor: &zplusItem.AlgFactor{}},
				Content:      &zplusItem.ContentData{Tags: map[int64]struct{}{}},
				Business:     &zplusItem.BusinessData{AlgNeedStyle: &zplusItem.AlgNeedStyle{}, OptimalStyle: &zplusItem.OptimalStyle{}},
				ColdStart:    &zplusItem.ColdStartData{},
				PredictInfo:  &zplusItem.PredictInfo{},
				StrategyInfo: &zplusItem.StrategyInfo{},
				SearchInfo:   &zplusItem.SearchInfo{},
				Promotion:    t.Promotion,
				Creative:     t.Creative,
			},
		}
		zagItem.SetBizItem(bizItem)
		frameItems = append(frameItems, zagItem)
	}

	return frameItems
}
