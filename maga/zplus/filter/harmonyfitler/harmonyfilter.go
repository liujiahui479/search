package harmonyfilter

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	harmonyMinVersion = "10.66.0"
)

type HarmonyFilter struct {
	*filter.TelemetryFilter

	NoSupportPluginType     []string `config:"noSupportPluginType"`
	NoSupportPluginPosition []string `config:"noSupportPluginPosition"`
}

func (f *HarmonyFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter

	return f, nil
}

func (f *HarmonyFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !f.isHarmony(ctx, requestCtx) {
		return items, nil
	}

	if !f.versionOk(ctx, requestCtx) {
		return nil, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if !f.isSupportPlugin(ctx, requestCtx, item) {
			continue
		}
		result = append(result, item)
	}

	return result, nil
}

func (f *HarmonyFilter) parseFilterIndustryConf(value string) ([]int64, error) {
	var conf []int64
	err := json.Unmarshal([]byte(value), &conf)
	return conf, err
}

func (f *HarmonyFilter) isHarmony(_ context.Context, requestCtx *model.FrameRequestContext) bool {
	return requestCtx.GetBizContext().PlatformType == modelContext.PlatformHarmonyApp
}

func (f *HarmonyFilter) versionOk(_ context.Context, requestCtx *model.FrameRequestContext) bool {
	return version.Compare(requestCtx.GetBizContext().ClientVersion, harmonyMinVersion)
}

func (f *HarmonyFilter) isSupportPlugin(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {

	for _, pluginCategory := range zplusItem.ZplusItem3(item).Creative.ContentPluginCategory {
		if slices.Contains(f.NoSupportPluginType, pluginCategory) {
			return false
		}
	}

	for _, pluginRelation := range zplusItem.ZplusItem3(item).Creative.ContentPluginRelation {
		pluginRelationSlice := strings.Split(pluginRelation, "-")
		if len(pluginRelationSlice) < 2 {
			continue
		}

		if slices.Contains(f.NoSupportPluginPosition, pluginRelationSlice[0]) {
			return false
		}

	}

	return true
}
