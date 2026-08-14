package contenttocreative

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type Logic struct {
	*filter.TelemetryFilter
	ContentLevelBatchKV db.BatchKV[model.FrameUniqueID, string] `inject:"contentLevelBatchKV"`
	Index               *indexdb.IndexLoader                    `inject:"index"`
}

func NewLogic(
	name string,
	config map[string]string,
	contentCpKV db.KV[model.FrameUniqueID, []*promotion.CreativePromotion],
	contentLevelBatchKV db.BatchKV[model.FrameUniqueID, string],
	index *indexdb.IndexLoader,
) *Logic {
	logic := &Logic{
		TelemetryFilter:     filter.NewTelemetryFilter(name, config),
		ContentLevelBatchKV: contentLevelBatchKV,
		Index:               index,
	}
	logic.TelemetryFilterFunc = logic.convert
	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	l.TelemetryFilterFunc = l.convert
	return l, nil
}

func (l *Logic) convert(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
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
		for _, cp := range cps {
			result = append(result, l.buildItem(reqCtx, item, cp, contentLevels[docID]))
		}
	}

	zplusContext.ZplusContext2(reqCtx.GetBizContext().Pandora).AddRecallItems(result)
	return result, nil
}

func (l *Logic) getCPs(ctx context.Context, docID model.FrameUniqueID) ([]*promotion.CreativePromotion, error) {
	if l.Index == nil {
		return nil, fmt.Errorf("index loader is nil")
	}

	return l.Index.Get(docID), nil
}

func (l *Logic) buildItem(reqCtx *model.FrameRequestContext, item *model.FrameItem, cp *promotion.CreativePromotion, contentLevel string) *model.FrameItem {
	zoneID := reqCtx.GetBizContext().ZoneID

	newItem := model.NewFrameItemData(reqCtx)

	commonItem := newItem.GetCommonItem()
	commonItem.SetId(item.GetCommonItem().Id())
	commonItem.SetRecallIndex(item.GetCommonItem().RecallIndex())
	commonItem.SetRecallGroup(item.GetCommonItem().RecallGroup())

	creative := cp.Creative()
	promotion := cp.Promotion()

	bizItem := item.GetBizItem()

	titles, originTitle := splitTitles(zplusItem.ZplusItem2(bizItem.Pandora).DocID, creative)

	newBizItem := &modelItem.Item{
		CreativeID: creative.CreativeID,
		UserID:     promotion.AdvertiserID,
		Pandora: &zplusItem.Item{
			DocID: zplusItem.ZplusItem2(bizItem.Pandora).DocID,
			Recall: &zplusItem.RecallSet{
				Types: zplusItem.ZplusItem2(bizItem.Pandora).GetRecall().Types,
			},
			Prediction:    zplusItem.Prediction{},
			Bill:          &zplusItem.Billing{},
			Titles:        titles,
			OriginalTitle: originTitle,
			CostType:      promotion.GetCostTypeByZoneID(zoneID),
			Ranking: &zplusItem.RankingData{
				AlgFactor: &zplusItem.AlgFactor{},
			},
			Content: &zplusItem.ContentData{
				Tags:  map[int64]struct{}{},
				Level: contentLevel,
			},
			Business: &zplusItem.BusinessData{
				OptimalStyle: &zplusItem.OptimalStyle{},
				AlgNeedStyle: &zplusItem.AlgNeedStyle{},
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

func splitTitles(id model.FrameUniqueID, creative *promotion.Creative) ([]*zplusItem.Title, *zplusItem.Title) {
	titles := make([]*zplusItem.Title, 0, len(creative.SearchDynamicTitles))
	var originalTitle *zplusItem.Title

	for titleID, v := range creative.SearchDynamicTitles {
		strTitleID := strconv.FormatInt(titleID, 10)
		title := &zplusItem.Title{
			ID:          strTitleID,
			ContentDoc:  id,
			QuestionID:  creative.QuestionID,
			Title:       v.Title,
			TitleSource: v.TitleSource,
			IsDynamic:   v.IsDynamic,
			Relation:    &zplusItem.Relation{},
			CacheID:     fmt.Sprintf("%s_%s", creative.ID, strTitleID),
		}
		titles = append(titles, title)
		if title.IsDynamic == 0 {
			originalTitle = title
		}
	}
	if originalTitle == nil {
		originalTitle = &zplusItem.Title{
			ID:         strconv.FormatInt(id.Id, 10),
			ContentDoc: id,
			QuestionID: creative.QuestionID,
			Title:      creative.Title,
			CacheID:    creative.ID,
			Relation:   &zplusItem.Relation{},
		}
		titles = append(titles, originalTitle)
	}
	if !creative.HasSearchDynamicTitle() {
		originalTitle.CacheID = creative.ID
	}

	return titles, originalTitle
}
