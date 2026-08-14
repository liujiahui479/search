package topic

import (
	"context"
	"slices"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: filter
type TopicFilter struct {
	*filter.TelemetryFilter
	TokenKV db.KV[tokendb.PlutusTokenKey, *tokendb.PlutusToken] `inject:"tokenKV"`
}

func (t *TopicFilter) InitLogic(name string, config map[string]string) (any, error) {
	t.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	t.TelemetryFilterFunc = t.Filter
	return t, nil
}

func (t *TopicFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneFloatCorner {
		return items, nil
	}

	contextTopic := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextTopic
	var topics []int64
	if contextTopic != nil {
		topics = typeconv.ToValue(contextTopic)
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if t.filter(ctx, item, topics) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (t *TopicFilter) filter(ctx context.Context, item *model.FrameItem, ctxTopicIDs []int64) bool {
	topicID := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.Topics
	rayTopicID, isConfig := tokendb.GetFloatCornerTopicID(ctx, t.TokenKV, item.GetBizItem().UserID)
	if isConfig {
		topicID = rayTopicID
	}
	if len(topicID) == 0 {
		return true
	}
	for _, id := range topicID {
		if slices.Contains(ctxTopicIDs, id) {
			return true
		}
	}
	return false
}
