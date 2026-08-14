package channelfilter

import (
	"context"
	"slices"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type ChannelFilter struct {
	*telemetry.TelemetryFilter
}

func (f *ChannelFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	f.TelemetryFunc = f.filter
	return f, nil
}

func (f *ChannelFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	zoneID := requestCtx.GetBizContext().ZoneID

	if zoneID != modelZone.AdZoneZhiMengFeed && zoneID != modelZone.AdZoneNuwa {
		return items, nil
	}

	channel := strconv.FormatInt(requestCtx.GetBizContext().ChannelID, 10)
	bundle := requestCtx.GetBizContext().BundleID
	rst := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		cfg := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf

		if f.allow(cfg, channel, bundle) {
			rst = append(rst, item)
		}
	}

	return rst, nil
}

func (f *ChannelFilter) allow(cfg *tokendb.UserDeliverConf, channel, bundle string) bool {
	if cfg == nil || len(cfg.ChannelPackage) == 0 {
		return true
	}

	packages, ok := cfg.ChannelPackage[channel]

	if !ok {
		return false
	}

	if len(packages) == 0 {
		return true
	}

	return slices.Contains(packages, bundle)
}
