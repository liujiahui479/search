package filler

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/duke-git/lancet/slice"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/extra"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	statsdFillWildcardTitle = "zplus-engine.wildcard.title.%d.filled.count"
	statsdFillSearchTag     = "zplus-engine.tag.%s.creative.%d.filled.count"
)

type SearchFiller struct {
	baseFiller       *BaseFiller
	searchBidBoostKV db.KV[string, float64]
	adIndustryTagKV  db.KV[int64, string]
}

func NewSearchFiller(
	bf *BaseFiller,
	searchBidBoostKV db.KV[string, float64],
	adIndustryTagKV db.KV[int64, string],
) *SearchFiller {
	return &SearchFiller{
		baseFiller:       bf,
		searchBidBoostKV: searchBidBoostKV,
		adIndustryTagKV:  adIndustryTagKV,
	}
}

func (f *SearchFiller) FillPromotionContents(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*promotion_deliver.PromotionContent {
	levels := f.getLevels(items)
	baseTrack := track.GenerateBaseTrackParam(requestCtx, user)
	results := make([]*promotion_deliver.PromotionContent, 0, len(items))
	for idx, item := range items {
		result := f.doFillContent(ctx, requestCtx, user, item, levels[idx], baseTrack, idx)
		if result != nil {
			results = append(results, result)
		}
	}

	return results
}

func (f *SearchFiller) doFillContent(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	level promotion_deliver.SearchLevel,
	baseTrack *track.BaseTrackParam,
	itemIdx int,
) *promotion_deliver.PromotionContent {
	result := &promotion_deliver.PromotionContent{}
	f.fillLogFieldParams(ctx, requestCtx, item)
	err := f.baseFiller.fillContentCommonInfo(ctx, requestCtx, user, item, baseTrack, result, itemIdx)
	if err != nil {
		log.Errorf(ctx, "[FillContentCommonInfoErr] err: %+v", err)
		return nil
	}

	f.fillPersonalInfo(ctx, requestCtx, item, level, result)

	if requestCtx.GetBizContext().Preview != nil {
		result.IsPreview = true
	}
	return result
}

func (f *SearchFiller) fillLogFieldParams(ctx context.Context, requestCtx *model.FrameRequestContext, itemData *model.FrameItem) {
	item := zplusItem.ZplusItem3(itemData)
	sb := extra.NewSearchBuilder(nil)

	ocpxType, ocpcConversionPrice, ocpxGoal := sb.HandleOcpcField(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.OcpxType = int(ocpxType)
	item.GetBusiness().DeliverLogInfo.OcpcConversionPrice = ocpcConversionPrice
	item.GetBusiness().DeliverLogInfo.OcpxGoal = int(ocpxGoal)

	dynamicTitleID, dynamicTitleSource, dynamicTitlePluginCtr := sb.HandleDynamicTitle(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.DynamicTitleID = dynamicTitleID
	item.GetBusiness().DeliverLogInfo.DynamicTitleSource = int(dynamicTitleSource)
	item.GetBusiness().DeliverLogInfo.DynamicTitlePluginCtr = dynamicTitlePluginCtr

	costType := sb.HandleCostType(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.CostType = int(costType)

	hasDynamicTitle := sb.HasDynamicTitle(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.HasDynamicTitle = hasDynamicTitle

	relInfo := sb.HandleRelInfo(ctx, itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.RelInfo = relInfo

	wildcardTitleSelectWords := sb.HandleWildcardTitleSelectWords(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.WildcardTitleSelectWords = wildcardTitleSelectWords

	relationScore := sb.HandleRelationScore(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.RelationScore = relationScore

	isPlantTree := sb.HandleIsPlantTree(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.IsPlantTree = isPlantTree

	exp := sb.HandleExp(ctx)
	item.GetBusiness().DeliverLogInfo.Exp = exp

	keywordID, keywordMatchType := sb.HandleSearchMatchKeyword(itemData.GetBizItem())
	item.GetBusiness().DeliverLogInfo.KeywordID = keywordID
	item.GetBusiness().DeliverLogInfo.KeywordMatchType = keywordMatchType

	item.GetBusiness().DeliverLogInfo.DeliverInfo = sb.HandleDeliverInfo(requestCtx.GetBizContext(), itemData.GetBizItem())
}

func (f *SearchFiller) fillPersonalInfo(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem,
	level promotion_deliver.SearchLevel, result *promotion_deliver.PromotionContent,
) {
	bizItem := zplusItem.ZplusItem3(item)
	result.IsVideoAnswer = bizItem.Creative.IsVideoAnswer
	result.Level = level

	result.BidPrice = f.handleBidPrice(ctx, bizItem, requestCtx)

	result.DynamicTitle = f.handleDynamicTitle(bizItem.Title, bizItem.Creative.CreativeID)

	result.ContentDetail = f.handleContentDetail(bizItem)

	result.RelationScore = defaultRelationScore
	if bizItem.Title != nil && bizItem.Title.Relation != nil {
		result.RelationScore = bizItem.Title.Relation.RelationScore
		result.RelationTaskScore = map[string]float64{
			"content_relevance_score": bizItem.Title.Relation.ContentRelateScore,
			"final_relevance_score":   bizItem.Title.Relation.TCRelateScore,
		}
	}

	result.IsPlantTree = bizItem.GetBusiness().IsPlantTree
	result.RecallType = f.handleRecallType(bizItem.GetRecall().Types)
	result.CompeteEcpm = int64(bizItem.GetRanking().ECPM * competeEcpmCoef)
	result.Priority = CurrencyPriority
	result.BizEncodedParams = f.generateBizEncodeColumns(result, requestCtx)
	result.AdvertiserTag = f.handleAdvTag(ctx, requestCtx, bizItem)
	result.IsTopQuery = zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.IsTopQuery()
	if bizItem.GetBusiness().OptimalStyle != nil && bizItem.GetBusiness().OptimalStyle.ImageStyle != nil {
		result.Images = bizItem.GetBusiness().OptimalStyle.ImageStyle.List
	}
}

func (f *SearchFiller) handleAdvTag(ctx context.Context, requestCtx *model.FrameRequestContext, bizItem *zplusItem.Item) string {

	if slice.Contain(bizItem.Creative.ContentPluginRelation, "2-99") && !bizItem.Creative.IsGoodsContent() {
		return ""
	}
	if requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_imagese"] == "1" {
		return bizItem.GetBusiness().OptimalStyle.TagStyleToken
	} else {

		if len(bizItem.Creative.SearchCardTag) > 0 && bizItem.Creative.SearchCardTag[0] != "" {
			return bizItem.Creative.SearchCardTag[0]
		}
	}
	return ""
}

func (f *SearchFiller) getLevels(items []*model.FrameItem) []promotion_deliver.SearchLevel {
	var second, third bool
	res := make([]promotion_deliver.SearchLevel, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		var itemLevel promotion_deliver.SearchLevel
		//nolint:gocritic
		if bizItem.GetBill().BidPrice <= searchBidLowThreshold {
			itemLevel = promotion_deliver.SearchLevel_LevelFifth
		} else if !second {
			itemLevel = promotion_deliver.SearchLevel_LevelSecond
			second = true
		} else if !third {
			itemLevel = promotion_deliver.SearchLevel_LevelThird
			third = true
		} else {
			itemLevel = promotion_deliver.SearchLevel_LevelFourth
		}
		res = append(res, itemLevel)
		bizItem.GetBusiness().Level = itemLevel
	}

	return res
}

func (f *SearchFiller) handleBidPrice(ctx context.Context, item *zplusItem.Item, requestCtx *model.FrameRequestContext) int64 {
	bidPrice := item.GetBill().BidPrice

	if !zplusContext.ZplusContext3(requestCtx).NatureRecall.IsNatureRecall {
		bidBoost, _ := f.searchBidBoostKV.Get(ctx, searchBidBoostCnfKey)
		bidPrice *= bidBoost
	}

	bidPrice *= item.GetRanking().AlgFactor.WeightCoef
	if item.GetRanking().AlgFactor.EcpmWeight >= ecpmWeightMin && item.GetRanking().AlgFactor.EcpmWeight <= ecpmWeightMax {
		bidPrice *= item.GetRanking().AlgFactor.EcpmWeight
	}
	return int64(bidPrice)
}

func (f *SearchFiller) handleDynamicTitle(title *zplusItem.Title, creativeID int64) *promotion_deliver.DynamicTitleInfo {

	if title == nil || !title.IsDyn() {
		return nil
	}
	if title.IsWildcardTitle() {
		statsd.Increment(fmt.Sprintf(statsdFillWildcardTitle, creativeID))
	}

	return &promotion_deliver.DynamicTitleInfo{
		DynamicTitleId: title.ID,
		DynamicTitle:   title.Title,
		DtContentId:    strconv.FormatInt(title.ContentDoc.Id, 10),
		DtContentType:  title.ContentDoc.DocType.String(),
		BertEmbedding:  title.BertEmbedding,
		SegmentResult:  title.Segment,
	}
}

func (f *SearchFiller) handleContentDetail(item *zplusItem.Item) *promotion_deliver.ContentDetail {
	originTitle := item.OriginalTitle
	var title string
	dynamicTitle := item.Title
	if (dynamicTitle == nil || !dynamicTitle.IsDyn()) && originTitle != nil {
		title = originTitle.Title
	} else if dynamicTitle != nil && dynamicTitle.IsDyn() {
		title = dynamicTitle.Title
	}

	var url string
	if item.GetCreative() != nil {
		url = item.GetCreative().LandingURL
	}
	return &promotion_deliver.ContentDetail{
		Title: title,
		Desc:  item.DynamicAbstract,
		Url:   url,
	}
}

func (f *SearchFiller) handleRecallType(recallTypes []zplusItem.RecallType) promotion_deliver.SearchRecallType {
	if len(recallTypes) == 0 {
		return promotion_deliver.SearchRecallType_RecallTypeUnKnown
	}

	var realRecallType promotion_deliver.SearchRecallType
	switch recallTypes[0] {
	case zplusItem.RecalltypeHot, zplusItem.RecalltypeCpm, zplusItem.RecalltypeBid:
		realRecallType = promotion_deliver.SearchRecallType_RecallTypeUnKnown
	case zplusItem.RecalltypeEmb:
		realRecallType = promotion_deliver.SearchRecallType_RecallTypeEmbedding
	case zplusItem.RecalltypeTerm:
		realRecallType = promotion_deliver.SearchRecallType_RecallTypeTerm
	default:
		realRecallType = promotion_deliver.SearchRecallType(recallTypes[0])
	}

	return realRecallType
}

func (f *SearchFiller) generateBizEncodeColumns(result *promotion_deliver.PromotionContent, requestCtx *model.FrameRequestContext) string {
	columns := make([]string, 0)
	var dynamicTitleStr string
	var ptCtID string
	var searchWord string
	if result.DynamicTitle != nil && result.DynamicTitle.DynamicTitleId != "" {
		dynamicTitleStr = fmt.Sprintf("dtid=%s", result.DynamicTitle.DynamicTitleId)
		columns = append(columns, dynamicTitleStr)
	}

	if result.CtId != "" {
		ptCtID = fmt.Sprintf("ctid=%s", result.CtId)
		columns = append(columns, ptCtID)
	}

	if zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query != "" {
		searchWord = fmt.Sprintf("sw=%s", zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.Query)
		columns = append(columns, searchWord)
	}

	return url.QueryEscape(strings.Join(columns, "&"))
}
