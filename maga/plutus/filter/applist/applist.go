package applist

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/appinstallationtargetingdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type AppListFilter struct {
	*filter.TelemetryFilter

	AppInstallDB *appinstallationtargetingdb.AppInstallDB `inject:"app_install_db"`
	Ray          *tokendb.MysqlKV                         `inject:"tokenKV"`
}

func (alf *AppListFilter) InitLogic(name string, config map[string]string) (any, error) {
	alf.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	alf.TelemetryFilterFunc = alf.filter
	return alf, nil
}

func (alf *AppListFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	cfg := alf.Ray.AppList()
	installed := user.GetBizUser().InstalledAPPList
	if requestCtx.GetBizContext().BundleID != "" && !slices.Contains(installed, requestCtx.GetBizContext().BundleID) {
		installed = append(installed, requestCtx.GetBizContext().BundleID)
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		inc, exc := alf.getTarget(item.GetBizItem().UserID)
		if !alf.checkAppTarget(requestCtx, installed, inc, exc) {
			continue
		}

		appList := cfg[item.GetBizItem().UserID]
		packageName := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
		switch appList {
		case 1:
			if slices.Contains(installed, packageName) {
				result = append(result, item)
			}
		default:
			result = append(result, item)
		}
	}
	return result, nil
}

func (alf *AppListFilter) getTarget(id int64) ([]string, []string) {
	return alf.AppInstallDB.Get(id)
}

func (alf *AppListFilter) checkAppTarget(requestCtx *model.FrameRequestContext, installed []string, inc []string, exc []string) bool {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}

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
