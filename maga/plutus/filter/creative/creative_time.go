package creative

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverfrequencydb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type CreativeTimeFilter struct {
	*filter.TelemetryFilter

	MaxCount         int                         `inject:"max_count"`
	Interval         int                         `inject:"interval"`
	ProtogenousCount int                         `inject:"protogenous_count"`
	XGConfig         *xgconfig.XGConfig          `inject:"xg_config"`
	DeliverFreqKV    *deliverfrequencydb.MysqlKV `inject:"deliverFrequencyKV"`
}

func (ct *CreativeTimeFilter) InitLogic(name string, config map[string]string) (any, error) {
	ct.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	ct.TelemetryFilterFunc = ct.Filter
	return ct, nil
}

func (ct *CreativeTimeFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if len(items) == 0 {
		return items, nil
	}

	pandoraCtx.CreativeFreqNextTime = requestCtx.GetBizContext().Timestamp.Unix() + int64(ct.Interval)
	return ct.deliverxFilter(ctx, requestCtx, user, items)
}

func (ct *CreativeTimeFilter) deliverxFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppRewardSelfWelfare {
		return items, nil
	}
	rst := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if ct.checkDeliverx(ctx, requestCtx, user, item) {
			rst = append(rst, item)
		}
	}
	return rst, nil
}

func (ct *CreativeTimeFilter) checkDeliverx(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) bool {
	deliverx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CreativeIDDeliverX[item.GetBizItem().CreativeID]

	if len(deliverx) == 0 {
		return true
	}
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
		return true
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid &&
		ct.XGConfig.NewInstallRetargetConfig()[pandoraItem.IndexAd.GetProductUUID()] != nil &&
		slices.Contains(pandoraCtx.NewInstallRetargetData.PackageNameList, pandoraItem.CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)) {
		return true
	}

	interval := ct.Interval
	maxCount := ct.MaxCount
	if pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeNative {
		maxCount = ct.ProtogenousCount
	}

	if rst := ct.DeliverFreqKV.CreativeStrategy(ctx, item.GetBizItem().CreativeID); rst != nil {
		if rst.Interval > 0 {
			interval = rst.Interval
		}
		if rst.Times > 0 {
			maxCount = rst.Times
		}
	}

	if ct.deliverUser(requestCtx, user, item) {
		interval = 86400
		maxCount = 1
	}

	if len(deliverx) >= maxCount {
		return false
	}

	if interval > 0 && deliverx[len(deliverx)-1]+int64(interval) >= requestCtx.GetBizContext().Timestamp.Unix() {
		return false
	}

	return true
}

func (ct *CreativeTimeFilter) deliverUser(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) bool {
	_, ok := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Config[item.GetBizItem().UserID]
	if !ok {
		return false
	}
	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil {
		return false
	}

	if deviceInfo.IMEI == "" && deviceInfo.OAID == "" && deviceInfo.IDFA == "" && len(deviceInfo.CAIDs) == 0 {
		return false
	}
	return true
}
