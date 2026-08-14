package applistnew

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type AppListNewFilter struct {
	*telemetry.TelemetryFilter
}

func (f *AppListNewFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	f.TelemetryFunc = f.filter
	return f, nil
}

func (f *AppListNewFilter) filter(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	newInstalled := user.GetBizUser().NewInstalledAPPList
	if len(newInstalled) == 0 {
		return items, nil
	}
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.checkAppList(item, newInstalled, requestCtx.GetBizContext().PlatformType) {
			ret = append(ret, item)
		}
	}
	return ret, nil
}

func (f *AppListNewFilter) checkAppList(item *model.FrameItem, newInstalled []string, platformType int64) bool {
	pkgName := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.GetPackageName(platformType)
	if slices.Contains(newInstalled, pkgName) {
		return false
	}
	return true
}
