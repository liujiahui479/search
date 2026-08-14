package contenttocreative

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type ByTargetLogic struct {
	*filter.TelemetryFilter
	ContentLevelBatchKV db.BatchKV[model.FrameUniqueID, string] `inject:"contentLevelBatchKV"`
	Index               *indexdb.IndexLoader                    `inject:"index"`
}

func NewByTargetLogic(
	name string,
	config map[string]string,
	contentCpKV db.KV[model.FrameUniqueID, []*promotion.CreativePromotion],
	contentLevelBatchKV db.BatchKV[model.FrameUniqueID, string],
	index *indexdb.IndexLoader,
) *ByTargetLogic {
	logic := &ByTargetLogic{
		TelemetryFilter:     filter.NewTelemetryFilter(name, config),
		ContentLevelBatchKV: contentLevelBatchKV,
		Index:               index,
	}
	logic.TelemetryFilterFunc = logic.convert
	return logic
}

func (l *ByTargetLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	l.TelemetryFilterFunc = l.convert
	return l, nil
}

func (l *ByTargetLogic) convert(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return []*model.FrameItem{}, nil
	}

	ids := make([]model.FrameUniqueID, 0, len(items))
	for _, item := range items {
		ids = append(ids, zplusItem.ZplusItem2(item.GetBizItem().Pandora).DocID)
	}

	contentLevels, err := l.ContentLevelBatchKV.Get(ctx, ids)
	if err != nil {
		log.Errorf(ctx, "get content level: %v", err)
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		docID := zplusItem.ZplusItem2(item.GetBizItem().Pandora).DocID
		cps, err := l.getCPs(ctx, docID)
		if err != nil {
			log.Errorf(ctx, "content id: %d, get creative and promotion: %v", docID.Id, err)
			continue
		}
		result = append(result, l.buildItemsByOrder(reqCtx, user, item, cps, contentLevels[docID])...)
	}

	zplusContext.ZplusContext2(reqCtx.GetBizContext().Pandora).AddRecallItems(result)
	return result, nil
}

func (l *ByTargetLogic) getCPs(ctx context.Context, docID model.FrameUniqueID) ([]*promotion.CreativePromotion, error) {
	if l.Index == nil {
		return nil, fmt.Errorf("index loader is nil")
	}

	return l.Index.Get(docID), nil
}

func (l *ByTargetLogic) buildItem(reqCtx *model.FrameRequestContext, item *model.FrameItem, cp *promotion.CreativePromotion, contentLevel string) *model.FrameItem {
	zoneID := reqCtx.GetBizContext().ZoneID

	newItem := model.NewFrameItemData(reqCtx)

	commonItem := newItem.GetCommonItem()
	commonItem.SetId(item.GetCommonItem().Id())
	commonItem.SetRecallIndex(item.GetCommonItem().RecallIndex())
	commonItem.SetRecallGroup(item.GetCommonItem().RecallGroup())

	creative := cp.Creative()
	promotion := cp.Promotion()

	bizItem := item.GetBizItem()
	sourceItem := zplusItem.ZplusItem2(bizItem.Pandora)
	sourceRecall := sourceItem.GetRecall()

	parentID := sourceItem.GetContent().GetParentID()
	if sourceItem.DocID.DocType == content.DocType_Answer && creative.QuestionID != 0 {
		parentID = creative.QuestionID
	}

	titles, originTitle := splitTitles(sourceItem.DocID, creative)

	newBizItem := &modelItem.Item{
		CreativeID: creative.CreativeID,
		UserID:     promotion.AdvertiserID,
		Pandora: &zplusItem.Item{
			DocID: sourceItem.DocID,
			Recall: &zplusItem.RecallSet{
				Types:                   append([]zplusItem.RecallType(nil), sourceRecall.Types...),
				Level:                   sourceRecall.Level,
				DeliverRatio:            sourceRecall.DeliverRatio,
				PreciseRankDeliverRatio: sourceRecall.PreciseRankDeliverRatio,
			},
			Prediction:    zplusItem.Prediction{},
			Bill:          &zplusItem.Billing{},
			Titles:        titles,
			OriginalTitle: originTitle,
			CostType:      promotion.GetCostTypeByZoneID(zoneID),
			IndustryID:    promotion.UserIndustryID,
			Ranking: &zplusItem.RankingData{
				AlgFactor: &zplusItem.AlgFactor{},
				BfFactor:  zplusItem.NewBfFactor(),
			},
			Content: &zplusItem.ContentData{
				Tags:        map[int64]struct{}{},
				TagValue:    sourceItem.GetContent().GetTagValue(),
				Level:       contentLevel,
				Score:       sourceItem.GetContent().GetScore(),
				ParentID:    parentID,
				AuthorID:    creative.AuthorID,
				ControlType: 0,
				Meta:        &zplusItem.FeedMeta{},
			},
			Business: &zplusItem.BusinessData{
				OptimalStyle:     &zplusItem.OptimalStyle{},
				AlgNeedStyle:     &zplusItem.AlgNeedStyle{},
				IsSecondCostUser: sourceItem.GetBusiness().IsSecondCostUser,
			},
			ColdStart:    &zplusItem.ColdStartData{},
			PredictInfo:  &zplusItem.PredictInfo{},
			StrategyInfo: &zplusItem.StrategyInfo{},
			SearchInfo:   &zplusItem.SearchInfo{},
			Promotion:    promotion,
			Creative:     creative,
		},
	}

	newItem.SetBizItem(newBizItem)
	return newItem
}

func (l *ByTargetLogic) buildItemsByOrder(
	reqCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	cps []*promotion.CreativePromotion,
	contentLevel string,
) []*model.FrameItem {
	targetCreatives := l.getTargetCreatives(user)
	result := make([]*model.FrameItem, 0, len(cps))
	for _, cp := range cps {
		if !l.validateTargetCreative(item, cp, targetCreatives) {
			continue
		}
		filled := l.buildItem(reqCtx, item, cp, contentLevel)
		if recallLevel, ok := targetCreatives[cp.Creative().CreativeID]; ok {
			zplusItem.ZplusItem3(filled).GetRecall().Level = recallLevel
		}
		result = append(result, filled)
	}

	return result
}

func (l *ByTargetLogic) getTargetCreatives(user *model.FrameUser) map[int64]int {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil || bizUser.HistoryData == nil {
		return nil
	}
	return bizUser.HistoryData.TargetCreatives
}

func (l *ByTargetLogic) validateTargetCreative(item *model.FrameItem, cp *promotion.CreativePromotion, targetCreatives map[int64]int) bool {
	if cp == nil || cp.Promotion() == nil || cp.Creative() == nil {
		return false
	}

	source := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
	creativeID := cp.Creative().CreativeID

	if source != nil && source.Creative != nil && source.Creative.CreativeID != 0 && source.Creative.CreativeID != creativeID {
		return false
	}

	if len(targetCreatives) > 0 {
		if _, ok := targetCreatives[creativeID]; !ok {
			return false
		}
	}

	return true
}
