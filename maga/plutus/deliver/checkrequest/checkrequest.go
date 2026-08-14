package checkrequest

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/go/cafe/config"
)

// @TYPE: filter
type CheckRequest struct {
	*telemetry.TelemetryFilter
}

func (cr *CheckRequest) InitLogic(name string, config map[string]string) (any, error) {
	cr.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	cr.TelemetryFunc = cr.filter
	return cr, nil
}

func (cr *CheckRequest) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	zoneID := requestCtx.GetBizContext().ZoneID

	if zoneID == zone.AdZoneZhiMengFeed && requestCtx.GetBizContext().Headers["is_5209"] != "1" {
		return nil, nil
	}

	cr.requestStatus(zoneID)

	if config.GetInt("deliver_switch", 0) == 0 {
		cr.deliverZoneTag("switch", zoneID)
		return nil, nil
	}

	if len(items) == 0 {
		cr.deliverZoneTag("no_item", zoneID)
		return items, nil
	}

	if pandoraCtx.Deliver.PreviewUser {
		cr.deliverZoneTag("preview_user", zoneID)
		return nil, nil
	}

	if requestCtx.GetBizContext().Headers["baggage-flow-tag"] == "1" {
		cr.deliverZoneTag("baggage", zoneID)
		return nil, nil
	}

	if plutusModel.IsPre() {
		cr.deliverZoneTag("pre", zoneID)
		return nil, nil
	}

	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil {
		cr.deliverZoneTag("device", zoneID)
		return nil, nil
	}

	if deviceInfo.IMEI == "" && deviceInfo.OAID == "" && deviceInfo.IDFA == "" && len(deviceInfo.CAIDs) == 0 &&
		deviceInfo.IDFAMd5 == "" && deviceInfo.OAIDMd5 == "" {
		cr.deliverZoneTag("device_id", zoneID)
		return nil, nil
	}

	if threshold, ok := cr.getUserCvrThreshold(requestCtx); ok {
		if pandoraCtx.Deliver.UserPCvr <= threshold {
			cr.deliverZoneTag("user_pcvr", zoneID)
			return nil, nil
		}
	}
	result := make([]*model.FrameItem, 0, len(items))
	userIDs := make(map[int64]struct{}, len(items))
	for _, item := range items {
		udc := pandoraCtx.Deliver.Config[item.GetBizItem().UserID]
		if udc == nil {
			continue
		}
		plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf = udc
		result = append(result, item)
		userIDs[item.GetBizItem().UserID] = struct{}{}
	}
	cr.recallStatus(zoneID, userIDs)
	return result, nil
}

func (cr *CheckRequest) getUserCvrThreshold(_ *model.FrameRequestContext) (threshold float64, ok bool) {
	thresholdString := config.GetString("user_cvr_threshold", "0")
	if threshold, err := strconv.ParseFloat(thresholdString, 64); err == nil {
		return threshold, true
	}
	return 0, false
}

func (cr *CheckRequest) deliverZoneTag(tag string, zone int64) {
	statsd.Increment(fmt.Sprintf("%s.deliver.zone.%d.tag.%s.count", zae.Service(), zone, tag))
}

func (cr *CheckRequest) requestStatus(zoneID int64) {
	statsd.Increment(fmt.Sprintf("plutus-adserver.deliver.zone.%d.request.status.count", zoneID))
}

func (cr *CheckRequest) recallStatus(zoneID int64, userIDs map[int64]struct{}) {
	for userID := range userIDs {
		statsd.Increment(fmt.Sprintf("plutus-adserver.deliver.recall.zone.%d.user.%d.count", zoneID, userID))
	}
}
