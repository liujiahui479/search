package prerank

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"github.com/chenyanchen/db"
)

type PrerankTitleMergeLogic struct {
	ApolloKv        db.KV[string, map[int64]struct{}]
	Float64ApolloKv db.KV[string, float64]
	*mapping.Paginator
}

func NewPrerankTitleMergeLogic(name string, config map[string]string, float64ApolloKv db.KV[string, float64], apolloKv db.KV[string, map[int64]struct{}]) *PrerankTitleMergeLogic {
	res := &PrerankTitleMergeLogic{
		Paginator:       mapping.NewPaginator(name, config),
		ApolloKv:        apolloKv,
		Float64ApolloKv: float64ApolloKv,
	}
	res.Func = res.process
	return res
}

func (r *PrerankTitleMergeLogic) InitLogic(name string, config map[string]string) (any, error) {
	apolloKV, err := genericdb.NewApolloKV[map[int64]struct{}]("zplus-alg-route",
		func(bytes []byte) (map[int64]struct{}, error) {
			if string(bytes) == "" {
				return make(map[int64]struct{}), nil
			}

			strValues := strings.Split(string(bytes), ",")

			intSet := make(map[int64]struct{})

			for _, strVal := range strValues {

				strVal = strings.TrimSpace(strVal)

				intVal, err := strconv.ParseInt(strVal, 10, 64)
				if err != nil {
					continue
				}

				intSet[intVal] = struct{}{}
			}
			return intSet, nil
		})
	if err != nil {
		return nil, err
	}

	float64KV, err := genericdb.NewApolloKV[float64]("zplus-alg-route", genericdb.ParseAsFloat64)
	if err != nil {
		return nil, err
	}

	r.ApolloKv = apolloKV
	r.Float64ApolloKv = float64KV

	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.process
	return r, nil
}

func (r *PrerankTitleMergeLogic) process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	bizContext := zplusContext.ZplusContext3(requestCtx)
	prerankItems := bizContext.Internal.PrerankItems

	prerankItems = r.calCtcvr(ctx, requestCtx, prerankItems)

	prerankItemsMap, prerankReleVanceMap := r.sortAndFilterItems(ctx, requestCtx, prerankItems)
	allTitleCount := 0
	algoTitleCount := 0

	fn := func(pageItems []*model.FrameItem) []*model.FrameItem {
		for index := range pageItems {
			bizItem := zplusItem.ZplusItem3(pageItems[index])
			aidynamicTitleMergeMap := bizItem.Business.AidynamicTitleMergeMap
			creativeID := pageItems[index].GetBizItem().CreativeID

			winTitles := []*zplusItem.Title{}
			if tempAlgoTitle, exist := prerankItemsMap[creativeID]; exist {
				allTitleCount += 1
				tempTitleString := tempAlgoTitle.Title
				tempTitleSource := tempAlgoTitle.TitleSource
				if tempAlgoTitle.TitleSource != zplusItem.TitleSourceAlgo {
					algoTitleCount += 1
				}
				tempTitle := aidynamicTitleMergeMap[tempTitleString]
				tempAiTitle := &zplusItem.Title{
					ID:          strconv.FormatInt(tempTitle.TitleID, 10),
					Title:       tempTitle.Title,
					CacheID:     fmt.Sprintf("%s_%s", bizItem.Creative.ID, strconv.FormatInt(tempTitle.TitleID, 10)),
					Relation:    &zplusItem.Relation{},
					TitleSource: tempTitleSource,
				}

				winTitles = append(winTitles, tempAiTitle)

				ReplaceTitleFeature(requestCtx, pageItems[index], tempAlgoTitle.Title)
			} else {
				log.Warnf(ctx, "prerank_title_selector1    %v ", creativeID)
			}
			if len(winTitles) > 0 {
				bizItem := zplusItem.ZplusItem3(pageItems[index])
				bizItem.Titles = winTitles
				bizItem.GetRanking().PreankRelevance = prerankReleVanceMap[creativeID]
			} else {
				log.Warnf(ctx, "prerank_title_selector2    %v ", creativeID)
			}
		}
		return pageItems
	}

	statsd.Gauge("zplus-engine.dynamic_title_merge.ratio", float64(algoTitleCount)/float64(allTitleCount))

	pageSize := config.GetIntByNamespace("application", "prerank_title_merge_page_size", 100)

	ret := slices.PaginateWithRet(items, pageSize, fn)

	bizContext.Internal.PrerankItems = nil

	return ret, nil
}

func (r *PrerankTitleMergeLogic) calCtcvr(ctx context.Context, requestCtx *model.FrameRequestContext, itemList []*model.FrameItem) []*model.FrameItem {
	for _, item := range itemList {

		bizItem := zplusItem.ZplusItem3(item)

		weight := 0.0
		if apolloValue, kvErr := r.Float64ApolloKv.Get(ctx, "dynamic_title_weight"+"1"); kvErr == nil && apolloValue > 0 {
			weight = float64(apolloValue)
		}

		bill := bizItem.GetBill()
		if !bill.OcpcSecondStage {

			bizItem.GetRanking().PreankCtcvr = bizItem.Prediction.PrerankCtr
		} else {

			bizItem.GetRanking().PreankCtcvr = bizItem.Prediction.PrerankCtr * bizItem.Prediction.PrerankCvr
		}

		bizItem.GetRanking().PreankCtcvr = bizItem.GetRanking().PreankCtcvr + weight*bizItem.Prediction.PrerankCtr
	}
	return itemList
}

func (r *PrerankTitleMergeLogic) sortAndFilterItems(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) (map[int64]promotion.AlgoAiTitle, map[int64]float32) {

	sort.Slice(items, func(i, j int) bool {
		itemI := items[i]
		itemJ := items[j]

		bizItemI := zplusItem.ZplusItem3(itemI)
		bizItemJ := zplusItem.ZplusItem3(itemJ)

		return bizItemI.GetRanking().PreankCtcvr > bizItemJ.GetRanking().PreankCtcvr
	})

	minPrerankRelevance := float32(0.2)
	apolloPrerankRelevance, kvErr := r.Float64ApolloKv.Get(ctx, "min_prerank_relevance")
	if kvErr == nil && apolloPrerankRelevance > 0 {
		minPrerankRelevance = float32(apolloPrerankRelevance)
	}

	bestMap := make(map[int64]promotion.AlgoAiTitle)
	fallbackMap := make(map[int64]promotion.AlgoAiTitle)
	maxRelevance := make(map[int64]float32)
	prerankReleVanceMap := make(map[int64]float32)

	for _, item := range items {

		bizItem := zplusItem.ZplusItem3(item)
		creativeID := bizItem.Creative.CreativeID
		tempTitleString := bizItem.GetBusiness().AiTitleString
		tempTitleSource := bizItem.GetBusiness().AiTitleSource
		prerankRelevance := bizItem.Prediction.PrerankRelevanceScore

		statsd.Gauge(fmt.Sprintf("zplus-engine.prerank_title_relevance_score.%s.request", "1"), float64(prerankRelevance))

		if _, exists := bestMap[creativeID]; exists {
			continue
		}

		if prerankRelevance >= minPrerankRelevance {

			bestMap[creativeID] = promotion.AlgoAiTitle{
				Title:       tempTitleString,
				TitleSource: tempTitleSource,
			}
			prerankReleVanceMap[creativeID] = prerankRelevance
		} else {

			currentMax, exists := maxRelevance[creativeID]
			if !exists || prerankRelevance > currentMax {
				maxRelevance[creativeID] = prerankRelevance
				fallbackMap[creativeID] = promotion.AlgoAiTitle{
					Title:       tempTitleString,
					TitleSource: tempTitleSource,
				}
				prerankReleVanceMap[creativeID] = prerankRelevance
			}
		}
	}

	result := make(map[int64]promotion.AlgoAiTitle)
	for creativeID, title := range bestMap {
		result[creativeID] = title
	}
	for creativeID, title := range fallbackMap {
		if _, exists := result[creativeID]; !exists {
			result[creativeID] = title
		}
	}
	return result, prerankReleVanceMap
}
