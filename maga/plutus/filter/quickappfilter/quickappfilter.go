package quickappfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type QuickDeviceFilter struct {
	*filter.TelemetryFilter
}

func (f *QuickDeviceFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *QuickDeviceFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	check, reason := f.check(requestCtx, user)
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() != creativedb.TargetTypeQuickApp {
			ret = append(ret, item)
			continue
		}
		if check {
			ret = append(ret, item)
		} else {
			statsd.Increment(fmt.Sprintf("plutus-adserver-tower.device_filter.zone.%d.creative.%d.reason.%s.count", requestCtx.GetBizContext().ZoneID, item.GetBizItem().CreativeID, reason))
		}
	}
	return ret, nil
}

func (f *QuickDeviceFilter) check(requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	device := user.GetBizUser().DeviceInfo
	if device == nil {
		return false, "device"
	}
	if device.Brand == "" {
		return false, "brand"
	}
	if device.Model == "" {
		return false, "model"
	}
	if requestCtx.GetBizContext().BundleID == "" {
		return false, "bundle_id"
	}
	return true, ""
}
