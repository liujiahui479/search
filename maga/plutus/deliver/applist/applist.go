package applist

import (
	"context"
	"slices"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type AppListFilter struct {
	*telemetry.TelemetryFilter
}

func (f *AppListFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	f.TelemetryFunc = f.filter
	return f, nil
}

func (f *AppListFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	installed := user.GetBizUser().InstalledAPPList
	if requestCtx.GetBizContext().BundleID != "" && !slices.Contains(installed, requestCtx.GetBizContext().BundleID) {
		installed = append(installed, requestCtx.GetBizContext().BundleID)
	}
	lastAppList := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.LastAppList

	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.checkAppList(requestCtx, user, item, installed, lastAppList) {
			ret = append(ret, item)
		} else if len(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.S2SImpTracks) > 0 {
			plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.NoClick = true
			ret = append(ret, item)
		}
	}
	return ret, nil
}

func (f *AppListFilter) checkAppList(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, installed []string, lastAppList []string) bool {
	zmZone := requestCtx.GetBizContext().ZoneID == modelZone.AdZoneNuwa || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed
	targetChannel := len(plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf.ChannelPackage) > 0
	zmID := (!zmZone) || user.MemberId() != 0
	apkName := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
	typ, inc, exc := f.getAppList(requestCtx.GetBizContext().ZoneID, plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf)
	if apkName != "" && strings.EqualFold(apkName, requestCtx.GetBizContext().BundleID) {
		return false
	}
	switch typ {
	case 0:
		return (zmID || targetChannel) && !slices.Contains(installed, apkName)
	case 1:
		return slices.Contains(installed, apkName)
	case 2:
		return zmID || targetChannel
	case 3:
		return slices.Contains(installed, apkName) && !slices.Contains(lastAppList, apkName)
	case 4:
		return f.checkAppTarget(installed, inc, exc)
	default:
		return zmID || targetChannel
	}
}

func (f *AppListFilter) getAppList(zone int64, udc *tokendb.UserDeliverConf) (int, []string, []string) {
	switch zone {
	case modelZone.AdZoneMAU:
		return udc.AppList5208, udc.IncAppList5208, udc.ExcAppList5208
	case modelZone.AdZoneNuwa, modelZone.AdZoneZhiMengFeed:
		return udc.AppList5209, udc.IncAppList5209, udc.ExcAppList5209
	default:
		return udc.AppList5311, udc.IncAppList5311, udc.ExcAppList5311
	}
}

func (f *AppListFilter) checkAppTarget(installed []string, inc []string, exc []string) bool {
	for _, t := range exc {
		if slices.Contains(installed, t) {
			return false
		}
	}
	if len(inc) == 0 {
		return true
	}
	for _, t := range inc {
		if slices.Contains(installed, t) {
			return true
		}
	}
	return false
}
