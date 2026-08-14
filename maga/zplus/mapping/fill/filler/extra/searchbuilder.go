package extra

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	commonItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type SearchBuilder struct {
	trackGenerator *track.Generator
}

func NewSearchBuilder(
	trackGenerator *track.Generator,
) *SearchBuilder {
	return &SearchBuilder{
		trackGenerator: trackGenerator,
	}
}

func (sb *SearchBuilder) buildTrackURLQueryInfo(ctx context.Context, param *BuilderParam, urlQueryInfo *model2.TrackURLQueryInfo) {
	sb.handleED(ctx, param, urlQueryInfo.ED)
	sb.handleQueryInfo(ctx, param, urlQueryInfo)
}

func (sb *SearchBuilder) handleED(ctx context.Context, param *BuilderParam, ed *model2.EncryptParam) {
	ocpxType, ocpcConversionPrice, ocpxGoal := sb.HandleOcpcField(param.Item)
	dynamicTitleID, dynamicTitleSource, _ := sb.HandleDynamicTitle(param.Item)
	item := zplusItem.ZplusItem2(param.Item.Pandora)
	promotion := item.Promotion

	ed.CostType = sb.HandleCostType(param.Item)
	ed.OcpxType = ocpxType
	ed.OcpxPrice = strconv.FormatFloat(ocpcConversionPrice, 'f', 6, 64)
	ed.OcpxGoal = ocpxGoal
	ed.DynamicTitleSource = dynamicTitleSource
	ed.TrafficSource = promotion.TrafficSource
	ed.DynamicTitleID = dynamicTitleID
	ed.HasDynamicTitle = sb.HasDynamicTitle(param.Item)
	if item.GetBusiness().SearchMatchKeyword != nil {
		ed.KeywordID = strconv.FormatInt(item.GetBusiness().SearchMatchKeyword.GetKeywordID(), 10)
		ed.KeywordMatchType = strconv.Itoa(int(item.GetBusiness().SearchMatchKeyword.GetMatchType()))
	}
	ed.SearchWord = zplusContext.ZplusContext3(param.RequestCtx).Features.QueryInfo.Query
	ed.EcpcStatus = promotion.EcpcStatus
	ed.ZPlusProductType = item.ProductType
	ed.AdBidPrice = promotion.AdSearchBidPrice
	ed.RelInfo = sb.HandleRelInfo(ctx, param.Item)
	ed.WildcardTitleSelectWords = sb.HandleWildcardTitleSelectWords(param.Item)
	ed.ServiceProvider = sb.HandleServiceProvider(param.Item)
}

func (sb *SearchBuilder) handleQueryInfo(ctx context.Context, param *BuilderParam, urlQueryInfo *model2.TrackURLQueryInfo) {
	if param.Item == nil {
		return
	}
	item := zplusItem.ZplusItem2(param.Item.Pandora)
	bizCtx := zplusContext.ZplusContext3(param.RequestCtx)
	_, _, dynamicTitlePluginCtr := sb.HandleDynamicTitle(param.Item)
	urlQueryInfo.ZaRequestID = param.RequestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID]
	urlQueryInfo.SearchWordIndustry = bizCtx.Industry
	urlQueryInfo.DynamicTitlePluginCtr = dynamicTitlePluginCtr

	if item.Title != nil && item.Title.Relation != nil {
		urlQueryInfo.RelationScore = item.Title.Relation.RelationScore
	}
	urlQueryInfo.IsPlantTree = sb.HandleIsPlantTree(param.Item)
	urlQueryInfo.Exp = sb.HandleExp(ctx)
}

func (sb *SearchBuilder) HandleSearchMatchKeyword(item *modelItem.Item) (string, string) {
	keywordID := ""
	keywordMatchType := ""
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	if bizItem.GetBusiness().SearchMatchKeyword != nil {
		keywordID = strconv.FormatInt(bizItem.GetBusiness().SearchMatchKeyword.GetKeywordID(), 10)
		keywordMatchType = strconv.Itoa(int(bizItem.GetBusiness().SearchMatchKeyword.GetMatchType()))
	}
	return keywordID, keywordMatchType
}

func (sb *SearchBuilder) HandleRelationScore(item *modelItem.Item) float64 {
	relationScore := 0.0
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	if bizItem.Title != nil && bizItem.Title.Relation != nil {
		relationScore = bizItem.Title.Relation.RelationScore
	}
	return relationScore
}

func (sb *SearchBuilder) HandleCostType(item *modelItem.Item) int8 {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	costType := bizItem.Promotion.CostType
	switch bizItem.GetBill().SearchAdvertiseType {
	case promotion.SearchAdvertiseTypeCPC, promotion.SearchAdvertiseTypeOCPC, promotion.SearchAdvertiseTypeOcpcSwCPC:
		costType = bizItem.Promotion.SearchCostType
	case promotion.SearchAdvertiseTypeOcpcUnSwCPC, promotion.SearchAdvertiseTypeOcpcUniversal:
		costType = promotion.CostTypeOCPX
	}

	return costType
}

func (sb *SearchBuilder) HandleOcpcField(item *modelItem.Item) (ocpxType int8, ocpcConversionPrice float64, ocpxGoal int64) {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	ocpxType = bizItem.Promotion.OcpxType
	ocpcConversionPrice = bizItem.Promotion.OcpxPrice
	ocpxGoal = bizItem.Promotion.OcpxGoal
	switch bizItem.GetBill().SearchAdvertiseType {
	case promotion.SearchAdvertiseTypeCPC, promotion.SearchAdvertiseTypeOCPC, promotion.SearchAdvertiseTypeOcpcSwCPC:
		if bizItem.GetBill().SearchAdvertiseType != promotion.SearchAdvertiseTypeCPC && bizItem.GetBill().OcpcSecondStage {
			ocpxType = promotion.OcpcStatusSecondStage
		}
		ocpcConversionPrice = bizItem.GetBill().OcpcConvPirce
		ocpxGoal = bizItem.Promotion.SearchOcpxGoal
	case promotion.SearchAdvertiseTypeOcpcUnSwCPC, promotion.SearchAdvertiseTypeOcpcUniversal:
		ocpxType = promotion.OcpcStatusSecondStage
		ocpcConversionPrice = bizItem.GetBill().OcpcConvPirce
		ocpxGoal = int64(ad.OcpxGoalEnum_PLUGIN_CLICK)
	}

	return ocpxType, ocpcConversionPrice, ocpxGoal
}

func (sb *SearchBuilder) HandleDynamicTitle(item *modelItem.Item) (titleID string, titleSource int8, titlePluginCtr float64) {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	title := bizItem.Title
	if title == nil {
		return "", 0, 0
	}

	if !title.IsDyn() {
		return "", 0, 0
	}

	titleID = title.ID
	if title.IsWildcardTitle() {
		titleID = strconv.FormatInt(bizItem.GetBusiness().MatchedWildcardTitle.GlobalID, 10)
	}

	return titleID, title.TitleSource, title.PlugCtr
}

func (sb *SearchBuilder) HasDynamicTitle(item *modelItem.Item) string {
	if zplusItem.ZplusItem2(item.Pandora).Creative.HasSearchDynamicTitle() {
		return hasDynamicTitleYes
	}
	return hasDynamicTitleNo
}

func (sb *SearchBuilder) HandleWildcardTitleSelectWords(item *modelItem.Item) string {
	if zplusItem.ZplusItem2(item.Pandora).GetBusiness().MatchedWildcardTitle == nil {
		return ""
	}

	return strings.Join(zplusItem.ZplusItem2(item.Pandora).GetBusiness().MatchedWildcardTitle.SelectedWords, ",")
}

func (sb *SearchBuilder) HandleServiceProvider(item *modelItem.Item) string {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	return strconv.Itoa(bizItem.Promotion.ServiceProvider)
}

func (sb *SearchBuilder) HandleRelInfo(ctx context.Context, item *modelItem.Item) string {
	bizItem := zplusItem.ZplusItem2(item.Pandora)
	if bizItem.Title == nil || bizItem.Title.Relation == nil {
		return ""
	}

	relation := bizItem.Title.Relation

	historyPdvr := "-1"
	if bizItem.Prediction.HistoryPDvr != 0 {
		historyPdvr = strconv.FormatFloat(bizItem.Prediction.HistoryPDvr, 'f', -1, 64)
	}

	relInfo := map[string]string{
		"rel_fs_correct":          strconv.FormatBool(relation.RelFsCorrect),
		"is_from_cache":           strconv.FormatBool(relation.IsFromCache),
		"rel_score":               strconv.FormatFloat(relation.RelationScore, 'f', -1, 64),
		"reason":                  relation.Reason,
		"content_rel_score":       strconv.FormatFloat(relation.ContentRelateScore, 'f', -1, 64),
		"title_content_rel_score": strconv.FormatFloat(relation.TCRelateScore, 'f', -1, 64),
		"rel_predicted":           strconv.FormatBool(relation.RelPredicted),
		"deep_cvr":                strconv.FormatFloat(bizItem.Prediction.DeepCvr, 'f', -1, 64),
		"clue_pdvr":               strconv.FormatFloat(bizItem.Prediction.DeepCvr, 'f', -1, 64),
		"order_pdvr":              strconv.FormatFloat(bizItem.Prediction.OrderCvr, 'f', -1, 64),
		"history_pdvr":            historyPdvr,
		"is_dy_selected":          strconv.FormatBool(bizItem.Title.IsDyn()),
		"recall_type_unique":      bizItem.GetRecall().Types[0].String(),
		"rel_bidding_factor":      strconv.FormatFloat(bizItem.GetRanking().AlgFactor.RelBiddingFactor, 'f', -1, 64),
	}
	strRelInfo, err := json.Marshal(relInfo)
	if err != nil {
		log.Warnf(ctx, "[HanldeRelInfoErr] json err: %+v", err)
	}
	return string(strRelInfo)
}

func (sb *SearchBuilder) HandleIsPlantTree(item *modelItem.Item) int {
	if zplusItem.ZplusItem2(item.Pandora).GetBusiness().IsPlantTree {
		return isPlantTreeYes
	}
	return isPlnatTreeNo
}

func (sb *SearchBuilder) handlePersonalExtra(ctx context.Context, trackParam *track.GenerateParam, extraInfo *commonItem.ZplusExtraInfo) {

	extraInfo.ImpressionTracks = append(extraInfo.ImpressionTracks, sb.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeDebugImpression)[0])
}

func (sb *SearchBuilder) HandleExp(ctx context.Context) string {
	sandboxID, err := strconv.ParseInt(os.Getenv("ZAE_SANDBOX_ID"), 10, 64)
	if err != nil {
		log.Errorf(ctx, "[HandleExpErr] err: %+v", err)
	}

	exp := fmt.Sprintf("zplus-search-%d", sandboxID)
	unitName := os.Getenv("ZHIHU_UNIT_NAME")
	if strings.HasPrefix(unitName, reformUnit) {
		exp = "exp_reform"
	}
	return exp
}

func (sb *SearchBuilder) HandleDeliverInfo(ctx *modelContext.Context, item *modelItem.Item) string {

	infos := map[string]string{
		"rank_score":      strconv.FormatFloat(zplusItem.ZplusItem2(item.Pandora).GetRanking().RankScore, 'f', 6, 64),
		"matched_words":   strings.Join(zplusContext.ZplusContext2(ctx.Pandora).Features.QueryInfo.MatchedTopQuery, ","),
		"ecpm":            strconv.FormatFloat(zplusItem.ZplusItem2(item.Pandora).GetRanking().ECPM, 'f', 6, 64),
		"ecpm_idx":        strconv.Itoa(zplusItem.ZplusItem2(item.Pandora).GetRanking().EcpmIdx),
		"MOScore":         strconv.FormatFloat(zplusItem.ZplusItem2(item.Pandora).GetRanking().MOScore, 'f', 6, 64),
		"deep_cvr_source": strconv.Itoa(zplusItem.ZplusItem2(item.Pandora).Prediction.DeepCvrLevel),
	}
	deliverInfo, _ := json.Marshal(infos)
	return string(deliverInfo)
}
