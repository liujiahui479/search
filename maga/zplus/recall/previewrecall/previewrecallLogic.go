package previewrecall

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/common/recall"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/datatransfer"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexredisdb"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type PreviewRecallLogic struct {
	*recall.Logger
	RecallType zplusItem.RecallType

	IndexDB *indexredisdb.RedisKV `inject:"IndexDB"`
}

func (r *PreviewRecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.realRecall
	r.RecallType = zplusItem.RecalltypeUnknown
	return r, nil
}

func (r *PreviewRecallLogic) realRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {

	preview := requestCtx.GetBizContext().Preview
	if preview == nil {
		return nil, nil
	}

	cpStr, err := r.IndexDB.GetCP(ctx, preview.CreativeID)
	if err != nil {
		log.Errorf(ctx, "preview recall get cp info from redis failed: %v, creativeID: %v", err, preview.CreativeID)
		return nil, err
	}

	cpData, err := datatransfer.SingleMsgProcess(ctx, []byte(cpStr), true)
	if err != nil {
		log.Errorf(ctx, "preview recall datatransfer cp data failed: %v, cpStr: %v", err, cpStr)
		return nil, err
	}

	frameItem, err := r.convertToFrameItem(ctx, requestCtx, cpData)
	if err != nil {
		log.Errorf(ctx, "preview recall convert to frame item failed: %v, cpData: %v", err, cpData)
		return nil, err
	}

	return []*model.FrameItem{frameItem}, nil
}

func (r *PreviewRecallLogic) convertToFrameItem(ctx context.Context, reqCtx *model.FrameRequestContext, cp *indexmodel.CPData) (*model.FrameItem, error) {
	zoneID := reqCtx.GetBizContext().ZoneID

	newItem := model.NewFrameItemData(reqCtx)

	commonItem := newItem.GetCommonItem()
	commonItem.SetId(&content.DocIdentity{
		DocType: cp.UniqueID.DocType,
		Id:      cp.UniqueID.Id,
	})
	commonItem.SetRecallIndex(int(zplusItem.RecalltypeUnknown))
	commonItem.SetRecallGroup(zplusItem.RecalltypeUnknown.String())

	creative := cp.Creative()
	promotion := cp.Promotion()

	newBizItem := &modelItem.Item{
		CreativeID: creative.CreativeID,
		UserID:     promotion.AdvertiserID,
		Pandora: &zplusItem.Item{
			DocID: cp.UniqueID,
			Recall: &zplusItem.RecallSet{
				Types: []zplusItem.RecallType{zplusItem.RecalltypeUnknown},
			},
			Prediction: zplusItem.Prediction{},
			Bill:       &zplusItem.Billing{},

			OriginalTitle: r.getTitle(ctx, cp),
			CostType:      promotion.GetCostTypeByZoneID(zoneID),
			Ranking: &zplusItem.RankingData{
				AlgFactor: &zplusItem.AlgFactor{},
			},
			Content: &zplusItem.ContentData{
				Tags: map[int64]struct{}{},
			},
			Business: &zplusItem.BusinessData{
				AlgNeedStyle: &zplusItem.AlgNeedStyle{},
				OptimalStyle: &zplusItem.OptimalStyle{},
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
	return newItem, nil
}

func (r *PreviewRecallLogic) getTitle(_ context.Context, cp *indexmodel.CPData) *zplusItem.Title {
	return &zplusItem.Title{
		ID:         strconv.FormatInt(cp.UniqueID.Id, 10),
		ContentDoc: cp.UniqueID,
		QuestionID: cp.Creative().QuestionID,
		Title:      cp.Creative().Title,
		Relation: &zplusItem.Relation{
			RelationScore: 1,
		},
	}
}
