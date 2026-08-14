package prerank

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/predict"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/cafe/config"
)

const (
	SEARCH = "search"
	SEP    = "\u001F"
)

type PrerankTitleFeatureBuilderLogic struct {
	*mapping.Paginator
	Float64ApolloKv db.KV[string, float64]
}

func NewPrerankTitleFeatureBuilderLogic(name string, config map[string]string, float64ApolloKv db.KV[string, float64]) *PrerankTitleFeatureBuilderLogic {
	res := &PrerankTitleFeatureBuilderLogic{
		Paginator:       mapping.NewPaginator(name, config),
		Float64ApolloKv: float64ApolloKv,
	}
	res.Func = res.process
	return res
}

func (r *PrerankTitleFeatureBuilderLogic) InitLogic(name string, config map[string]string) (any, error) {

	float64KV, err := genericdb.NewApolloKV[float64]("zplus-alg-route", genericdb.ParseAsFloat64)
	if err != nil {
		log.Fatalf(context.Background(), "new cost start point kv err: %v", err)
	}
	r.Float64ApolloKv = float64KV
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.process
	return r, nil
}

func (l *PrerankTitleFeatureBuilderLogic) process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	bizContext := zplusContext.ZplusContext3(requestCtx)
	itemsRow := l.buildTitleContentFeature(ctx, requestCtx, user, items, "qwen25-72b-yace", SEP)
	bizContext.Internal.PrerankItems = itemsRow
	return items, nil
}

func (l *PrerankTitleFeatureBuilderLogic) buildTitleContentFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem, modelName string, sep string) []*model.FrameItem {

	query := zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query

	queryKey := modelName + sep + query

	noDynamicCreativeList := make([]int64, 0, len(items))

	maxPrerankTitleNum := 20
	tempValue, kvErr := l.Float64ApolloKv.Get(ctx, "max_prerank_title_num")
	if kvErr != nil && tempValue > 0 {
		maxPrerankTitleNum = int(tempValue)
	}

	fn := func(pageItems []*model.FrameItem) []*model.FrameItem {
		localRand := rand.New(rand.NewPCG(uint64(user.MemberId()), uint64(user.MemberId())))
		itemsRow := make([]*model.FrameItem, 0, len(pageItems))
		for _, item := range pageItems {
			statsd.Count(fmt.Sprintf("zplus-engine.dynamic_title_feature_builder.%s.request", "1"), 1)
			bizItem := zplusItem.ZplusItem3(item)
			contentAiTitleMap := bizItem.Creative.ContentAITitle
			creativeAiTitleMap := bizItem.Creative.CreativeAITitle
			mergedTitleList := make([]promotion.AiTitle, 0, maxPrerankTitleNum)

			wildcardTitleMap, whiteManualTitles, whiteManualTitle2TitleSourceMap := l.getWildCardTitle(bizItem)

			if bizItem.Creative.AiTitleSwitch == promotion.DynamicTitleOpen {

				if tempContentAiTitleMap, exist := contentAiTitleMap[SEARCH]; exist {
					if tempContentAiTitleList, exist2 := tempContentAiTitleMap[queryKey]; exist2 {
						mergedTitleList = append(mergedTitleList, tempContentAiTitleList...)
					}
				}
				if tempContentAiTitleMap, exist := creativeAiTitleMap[SEARCH]; exist {
					if tempContentAiTitleList, exist2 := tempContentAiTitleMap[queryKey]; exist2 {
						mergedTitleList = append(mergedTitleList, tempContentAiTitleList...)
					}
				}
				if len(mergedTitleList) == 0 {

					statsd.Count(fmt.Sprintf("zplus-engine.dynamic_title_feature_builder.%s.zero", "1"), 1)
					mergedTitleList = append(mergedTitleList, l.getRandomTitle(localRand, contentAiTitleMap, maxPrerankTitleNum)...)
				}
				if len(mergedTitleList) == 0 {

					statsd.Count(fmt.Sprintf("zplus-engine.dynamic_title_feature_builder.%s.zero1", "1"), 1)
					noDynamicCreativeList = append(noDynamicCreativeList, item.GetBizItem().CreativeID)
				}
			}
			for _, aiTitle := range whiteManualTitles {
				mergedTitleList = append(mergedTitleList, aiTitle)
				if bizItem.Creative.AiTitleSwitch == promotion.DynamicTitleOpen {

					break
				}
			}
			for _, aiTitle := range wildcardTitleMap {
				mergedTitleList = append(mergedTitleList, aiTitle)
			}

			tempId, _ := strconv.ParseInt(bizItem.OriginalTitle.ID, 10, 64)
			mergedTitleList = append(mergedTitleList, promotion.AiTitle{
				TitleID: tempId,
				Title:   bizItem.OriginalTitle.Title,
			})

			bizItem.Business.AidynamicTitleMergeMap = l.buildTitleMap(mergedTitleList)

			for _, replaceTitle := range mergedTitleList {

				clonedItem := CopyItemAndReplaceTitleFeature(requestCtx, item, replaceTitle.Title)
				l.replaceTitleSource(clonedItem, item, replaceTitle.Title, wildcardTitleMap, whiteManualTitle2TitleSourceMap)
				if clonedItem != nil {
					itemsRow = append(itemsRow, clonedItem)
				} else {
					statsd.Count("zplus-engine.dynamic_title_feature_builder.cloned_item.isnil", 1)
				}
			}
		}

		return itemsRow
	}

	pageSize := config.GetIntByNamespace("application", "prerank_title_feature_builder_page_size", 100)

	ret := slices.PaginateWithRet(items, pageSize, fn)

	return ret
}

func (l *PrerankTitleFeatureBuilderLogic) buildTitleMap(titles []promotion.AiTitle) map[string]promotion.AiTitle {
	result := make(map[string]promotion.AiTitle, len(titles))

	for _, title := range titles {
		result[title.Title] = title
	}

	return result
}

func (l *PrerankTitleFeatureBuilderLogic) getRandomTitle(localRand *rand.Rand, contentAiTitleMap map[string]map[string][]promotion.AiTitle, maxNum int) []promotion.AiTitle {
	result := make([]promotion.AiTitle, 0, maxNum)
	if tempContentAiTitleMap, exist := contentAiTitleMap[SEARCH]; exist {
		for _, tempV := range tempContentAiTitleMap {
			if len(tempV) == 0 {
				continue
			}
			index := localRand.IntN(len(tempV))
			result = append(result, tempV[index])
			if len(result) >= maxNum {
				break
			}
		}
	}
	return result
}

func (l *PrerankTitleFeatureBuilderLogic) getWildCardTitle(bizItem *zplusItem.Item) (map[string]promotion.AiTitle, map[string]promotion.AiTitle, map[string]int8) {
	wildcardTitles := make(map[string]promotion.AiTitle)
	whiteManualTitles := make(map[string]promotion.AiTitle)
	whiteManualTitle2TitleSourceMap := make(map[string]int8)

	for _, tempWildcardTitle := range bizItem.Titles {
		tempId, _ := strconv.ParseInt(tempWildcardTitle.ID, 10, 64)
		aiTitle := promotion.AiTitle{
			TitleID: tempId,
			Title:   tempWildcardTitle.Title,
		}

		if tempWildcardTitle.TitleSource == zplusItem.TitleSourceWildcard {
			wildcardTitles[tempWildcardTitle.Title] = aiTitle
			whiteManualTitle2TitleSourceMap[tempWildcardTitle.Title] = tempWildcardTitle.TitleSource
		} else if tempWildcardTitle.TitleSource == zplusItem.TitleSourceChatgptWhite ||
			tempWildcardTitle.TitleSource == zplusItem.TitleSourceManualInput ||
			tempWildcardTitle.TitleSource == zplusItem.TitleSourceAlgoOld {

			whiteManualTitles[tempWildcardTitle.Title] = aiTitle
			whiteManualTitle2TitleSourceMap[tempWildcardTitle.Title] = tempWildcardTitle.TitleSource
		}
	}

	return wildcardTitles, whiteManualTitles, whiteManualTitle2TitleSourceMap
}

func (l *PrerankTitleFeatureBuilderLogic) replaceTitleSource(clonedItem *model.FrameItem, item *model.FrameItem, replaceTitleString string, wildcardTitleMap map[string]promotion.AiTitle, whiteManualTitle2TitleSourceMap map[string]int8) {

	bizItem := zplusItem.ZplusItem3(item)
	clonedItemBizItem := zplusItem.ZplusItem3(clonedItem)
	clonedItemBizItem.GetBusiness().AiTitleString = replaceTitleString
	if _, exist := wildcardTitleMap[clonedItemBizItem.GetBusiness().AiTitleString]; exist {

		clonedItemBizItem.GetBusiness().AiTitleSource = zplusItem.TitleSourceWildcard
	} else if _, exist := whiteManualTitle2TitleSourceMap[clonedItemBizItem.GetBusiness().AiTitleString]; exist {

		clonedItemBizItem.GetBusiness().AiTitleSource = whiteManualTitle2TitleSourceMap[clonedItemBizItem.GetBusiness().AiTitleString]
	} else if clonedItemBizItem.GetBusiness().AiTitleString == bizItem.OriginalTitle.Title {

		clonedItemBizItem.GetBusiness().AiTitleSource = zplusItem.TitleSourceOrigin
	} else {

		clonedItemBizItem.GetBusiness().AiTitleSource = zplusItem.TitleSourceAlgo
	}
}

func CopyItemAndReplaceTitleFeature(requestCtx *model.FrameRequestContext, item *model.FrameItem, replaceTitleString string) *model.FrameItem {

	clonedItem := new(model.FrameItem)
	*clonedItem = *item
	clonedItemPandora := *clonedItem.GetBizItem()
	clonedItem.SetBizItem(&clonedItemPandora)
	clonedItemBizItem := *zplusItem.ZplusItem2(clonedItemPandora.Pandora)
	clonedItemPandora.Pandora = &clonedItemBizItem
	business := *clonedItemBizItem.GetBusiness()
	clonedItemBizItem.Business = &business
	ranking := *clonedItemBizItem.GetRanking()
	clonedItemBizItem.Ranking = &ranking

	ReplaceTitleFeature(requestCtx, clonedItem, replaceTitleString)
	return clonedItem
}

func ReplaceTitleFeature(requestCtx *model.FrameRequestContext, item *model.FrameItem, replaceTitleString string) {

	bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

	fc := *bizItem.GetContent()
	bizItem.Content = &fc

	var fi serving.FeatureInfo
	if fc.FeatureInfo != nil {
		fi = *fc.FeatureInfo
	} else {
		fi = serving.FeatureInfo{}
	}
	bizItem.Content.FeatureInfo = &fi

	var ci feature.ContentInfo
	if fi.ContentInfo != nil {
		ci = *fi.ContentInfo
	} else {
		ci = feature.ContentInfo{}
	}
	bizItem.Content.FeatureInfo.ContentInfo = &ci

	if bizItem.Content.GetEmbeddingFeature() == nil {
		return
	}
	zplusSearchContentNew := predict.BuildZplusSearchContent(item, requestCtx)
	zplusSearchContentNew.Content = &content.ZplusSearchItem{
		ItemId:         bizItem.Content.GetEmbeddingFeature().ItemId,
		AuthorId:       bizItem.Content.GetEmbeddingFeature().AuthorId,
		IsMarked:       bizItem.Content.GetEmbeddingFeature().IsMarked,
		IsPmarked:      bizItem.Content.GetEmbeddingFeature().IsPmarked,
		IsMmarked:      bizItem.Content.GetEmbeddingFeature().IsMmarked,
		TopicIdSet:     bizItem.Content.GetEmbeddingFeature().TopicIdSet,
		DomainIdSet:    bizItem.Content.GetEmbeddingFeature().DomainIdSet,
		TopicNameSet:   bizItem.Content.GetEmbeddingFeature().TopicNameSet,
		DomainNameSet:  bizItem.Content.GetEmbeddingFeature().DomainNameSet,
		WordNum:        bizItem.Content.GetEmbeddingFeature().WordNum,
		UpvotedNum:     bizItem.Content.GetEmbeddingFeature().UpvotedNum,
		DownvotedNum:   bizItem.Content.GetEmbeddingFeature().DownvotedNum,
		CommentedNum:   bizItem.Content.GetEmbeddingFeature().CommentedNum,
		CollectedNum:   bizItem.Content.GetEmbeddingFeature().CollectedNum,
		ThankedNum:     bizItem.Content.GetEmbeddingFeature().ThankedNum,
		ReportedNum:    bizItem.Content.GetEmbeddingFeature().ReportedNum,
		NohelpNum:      bizItem.Content.GetEmbeddingFeature().NohelpNum,
		MmarkedNum:     bizItem.Content.GetEmbeddingFeature().MmarkedNum,
		PmarkedNum:     bizItem.Content.GetEmbeddingFeature().PmarkedNum,
		RecommendedNum: bizItem.Content.GetEmbeddingFeature().RecommendedNum,
		AuthorizedNum:  bizItem.Content.GetEmbeddingFeature().AuthorizedNum,
		Title:          replaceTitleString,
		Pv:             bizItem.Content.GetEmbeddingFeature().Pv,
		OpposeNum:      bizItem.Content.GetEmbeddingFeature().OpposeNum,
		LikedNum:       bizItem.Content.GetEmbeddingFeature().LikedNum,
		CardNum:        bizItem.Content.GetEmbeddingFeature().CardNum,
		PayNum:         bizItem.Content.GetEmbeddingFeature().PayNum,
		Vector_64D:     bizItem.Content.GetEmbeddingFeature().Vector_64D,
		Vector_128D:    bizItem.Content.GetEmbeddingFeature().Vector_128D,
		TitleTerms:     bizItem.Content.GetEmbeddingFeature().TitleTerms,
		Position:       bizItem.Content.GetEmbeddingFeature().Position,
	}
	bizItem.GetContent().GetFeatureInfo().GetContentInfo().ZplusSearchContent = &zplusSearchContentNew
}
