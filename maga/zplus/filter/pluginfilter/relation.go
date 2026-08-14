package pluginfilter

import (
	"context"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/mapslice"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type PluginTypeFilter struct {
	*filter.TelemetryFilter

	PluginTypeBlacklist map[string]struct{} `inject:"pluginTypes"`

	PrivateMessageMinVersion string `inject:"privateMessageMinVersion"`
	PrivateMessagePluginType string `inject:"privateMessagePluginType"`
}

func (f *PluginTypeFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *PluginTypeFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if requestCtx.GetBizContext().ZoneID != zone.AdZoneSearch {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))

	switch user.GetBizUser().DeviceInfo.PlatformOS {
	case zplusUser.OsMacOS, zplusUser.OsWindows:
		for _, item := range items {
			bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

			if mapslice.ContainsOne(f.PluginTypeBlacklist, bizItem.Creative.ContentPluginRelation) {
				continue
			}
			result = append(result, item)
		}
		return result, nil
	default:
		if f.isPrivateMessageVersion(ctx, requestCtx) {
			return items, nil
		}

		for _, item := range items {
			if f.existPrivateMessagePlugin(ctx, requestCtx, item) {
				continue
			}
			result = append(result, item)
		}

		return result, nil
	}
}

func (f *PluginTypeFilter) isPrivateMessageVersion(ctx context.Context, requestCtx *model.FrameRequestContext) bool {
	return version.Compare(requestCtx.GetBizContext().ClientVersion, f.PrivateMessageMinVersion)
}

func (f *PluginTypeFilter) existPrivateMessagePlugin(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	bizItem := zplusItem.ZplusItem3(item)
	for _, contentPluginRelation := range bizItem.Creative.ContentPluginRelation {
		pluginRelationSlice := strings.Split(contentPluginRelation, "-")
		if len(pluginRelationSlice) >= 2 {
			if pluginRelationSlice[1] == f.PrivateMessagePluginType {
				return true
			}
		}
	}
	return false
}
