package targetcreative

import (
	"context"
	"fmt"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

// @TYPE: filter
type TargetCreativeFilter struct {
	*filter.TelemetryFilter

	TokenKV *tokendb.MysqlKV `inject:"tokenKV"`
}

func (t *TargetCreativeFilter) InitLogic(name string, config map[string]string) (any, error) {
	t.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	t.TelemetryFilterFunc = t.Filter
	return t, nil
}

func (t *TargetCreativeFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	contentCreativeIDs := t.TokenKV.GetContentCreativeID()

	if len(contentCreativeIDs) == 0 {
		return items, nil
	}
	var key string
	if articleID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextArticleID; articleID > 0 {
		key = fmt.Sprintf("post:%d", articleID)
	} else if answerID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextAnswerID; answerID > 0 {
		key = fmt.Sprintf("answer:%d", answerID)
	}

	var putCreativeIDs []int64
	var allConfigCreativeIDs []int64

	creatives := contentCreativeIDs[key]
	if creatives != nil {
		putCreativeIDs = creatives.CreativeID
	}
	for _, val := range contentCreativeIDs {
		allConfigCreativeIDs = append(allConfigCreativeIDs, val.CreativeID...)
	}
	if len(putCreativeIDs) > 0 {
		return t.checkPutContentCreative(requestCtx, items, putCreativeIDs), nil
	}
	return t.checkAllCreative(items, allConfigCreativeIDs), nil
}

func (t *TargetCreativeFilter) checkAllCreative(items []*model.FrameItem, allConfigCreativeIDs []int64) []*model.FrameItem {
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		if !slices.Contains(allConfigCreativeIDs, item.GetBizItem().CreativeID) {
			results = append(results, item)
		}
	}
	return results
}

func (t *TargetCreativeFilter) checkPutContentCreative(requestCtx *model.FrameRequestContext, items []*model.FrameItem, putCreativeIDs []int64) []*model.FrameItem {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppAnswerNewBig && requestCtx.GetBizContext().ZoneID != modelZone.AdZoneArticleBottom {
		return nil
	}
	results := make([]*model.FrameItem, 0, len(items))
	minPriceCreativeIDs := make([]int64, 0, len(items))
	for _, item := range items {
		if slices.Contains(putCreativeIDs, item.GetBizItem().CreativeID) {
			results = append(results, item)
			minPriceCreativeIDs = append(minPriceCreativeIDs, item.GetBizItem().CreativeID)
		}
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContentCreativeID = minPriceCreativeIDs
	return results
}
