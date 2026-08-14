package dreamcreativetarget

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/dreamcreativetarget"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
)

// @TYPE: filter
type DreamCreativeTargetFilter struct {
	*filter.TelemetryFilter

	DreamCreativeTargetKV db.KV[dreamcreativetarget.Key, bool] `inject:"dreamCreativeTargetKV"`
}

func (t *DreamCreativeTargetFilter) InitLogic(name string, config map[string]string) (any, error) {
	t.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	t.TelemetryFilterFunc = t.Filter
	return t, nil
}

func (t *DreamCreativeTargetFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed || requestCtx.GetBizContext().ChannelID == 0 {
		return items, nil
	}
	channelID := cast.ToString(requestCtx.GetBizContext().ChannelID)
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		key := dreamcreativetarget.Key{
			CreativeID: item.GetBizItem().CreativeID,
			ChannelID:  channelID,
			PosID:      requestCtx.GetBizContext().ThirdZoneID,
		}
		target, err := t.DreamCreativeTargetKV.Get(ctx, key)
		if err != nil {
			log.Errorf(ctx, "dreamcreativetarget filter get kv error: %v", err)
		}
		if !target {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}
