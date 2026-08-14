package channelposadidcost

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
)

const (
	apolloKeyPackageVsAdidRatio = "CHANNEL_POS_PACKAGE_ADID_COST_FILTER_RATIO"
	defaultPackageVsAdidRatio   = 0.1
)

// @TYPE: filter
type ChannelPosAdidCostFilter struct {
	*filter.TelemetryFilter
}

func (c *ChannelPosAdidCostFilter) InitLogic(name string, cfg map[string]string) (any, error) {
	c.TelemetryFilter = filter.NewTelemetryFilter(name, cfg)
	c.TelemetryFilterFunc = c.Filter

	config.SubscribeToNamespaces(context.Background(), apollo.ZPlusAlgRoute)
	return c, nil
}

func (c *ChannelPosAdidCostFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType != plutusContext.ChannelTypeProbe {
		return items, nil
	}

	ratio := defaultPackageVsAdidRatio
	if v := config.GetStringByNamespace(apollo.ZPlusAlgRoute, apolloKeyPackageVsAdidRatio, "0.1"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 {
			ratio = f
		}
	}

	if ratio <= 0 {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	channel := requestCtx.GetBizContext().ChannelID
	posId := requestCtx.GetBizContext().ThirdZoneID
	BundleID := requestCtx.GetBizContext().BundleID
	metricBundleID := strings.ReplaceAll(BundleID, ".", "_")
	if metricBundleID == "" {
		metricBundleID = "empty_bundle_id"
	}

	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.filter_channelposadidcost.%d.%s.%s.before_total_size", channel, posId, metricBundleID), float64(len(items)))

	for _, item := range items {
		biz := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if biz.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp &&
			biz.ChannelPosAdidCost > 0 &&
			biz.ChannelPosPackageAdidCost > float32(ratio)*biz.ChannelPosAdidCost {
			continue
		}

		if biz.ChannelPosAdidCost > 0 {
			results = append(results, item)
		}
	}

	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.filter_channelposadidcost.%d.%s.%s.total_size", channel, posId, metricBundleID), float64(len(results)))

	return results, nil
}
