package pluginrelationv2filter

import (
	"context"
	"slices"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/mapslice"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/creativecostdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	defaultPcConditionalPluginStartCost = 10000
	defaultPcConditionalPluginCostProp  = 0.33
	defaultFeedRootPluginVersion        = "7.1.1"
	defaultNoPluginRelation             = "2-99"
	defaultPrivateMessagePluginType     = "message"
	defaultPrivateMessageMinVersion     = "10.68.0"
)

type PluginRelationFilterV2 struct {
	*filter.TelemetryFilter

	CreativeCostKV db.KV[int64, *creativecostdb.CreativeCost] `inject:"creativeCostKV"`

	UnsupportedPCPluginTypes map[string]struct{} `config:"unsupportedPCPluginTypes"`
	PCConditionalPluginTypes map[string]struct{} `config:"pcConditionalPluginTypes"`

	PCConditionalPluginStartCost float64 `config:"pcConditionalPluginStartCost"`
	PCConditionalPluginCostProp  float64 `config:"pcConditionalPluginCostProp"`

	FeedRootPluginVersion    string `config:"feedRootPluginVersion"`
	NoPluginRelation         string `config:"noPluginRelation"`
	PrivateMessageMinVersion string `config:"privateMessageMinVersion"`
	PrivateMessagePluginType string `config:"privateMessagePluginType"`
}

func (f *PluginRelationFilterV2) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter

	if f.PCConditionalPluginStartCost == 0 {
		f.PCConditionalPluginStartCost = defaultPcConditionalPluginStartCost
	}
	if f.PCConditionalPluginCostProp == 0 {
		f.PCConditionalPluginCostProp = defaultPcConditionalPluginCostProp
	}
	if f.FeedRootPluginVersion == "" {
		f.FeedRootPluginVersion = defaultFeedRootPluginVersion
	}
	if f.NoPluginRelation == "" {
		f.NoPluginRelation = defaultNoPluginRelation
	}
	if f.PrivateMessageMinVersion == "" {
		f.PrivateMessageMinVersion = defaultPrivateMessageMinVersion
	}
	if f.PrivateMessagePluginType == "" {
		f.PrivateMessagePluginType = defaultPrivateMessagePluginType
	}

	return f, nil
}

func (f *PluginRelationFilterV2) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	switch user.GetBizUser().DeviceInfo.PlatformOS {
	case zplusUser.OsMacOS, zplusUser.OsWindows:
		return f.pcFilter(ctx, items)
	default:
		return f.appFilter(requestCtx, items), nil
	}
}

func (f *PluginRelationFilterV2) pcFilter(ctx context.Context, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil || bizItem.Creative == nil || bizItem.Promotion == nil {
			continue
		}

		if mapslice.ContainsOne(f.UnsupportedPCPluginTypes, bizItem.Creative.ContentPluginCategory) {
			continue
		}

		if mapslice.ContainsOne(f.PCConditionalPluginTypes, bizItem.Creative.ContentPluginCategory) || bizItem.Promotion.IsOpenEcpc() {
			ok, err := f.canDeliverConditionalPlugin(ctx, bizItem.Creative.CreativeID)
			if err != nil || !ok {
				continue
			}
		}

		result = append(result, item)
	}
	return result, nil
}

func (f *PluginRelationFilterV2) appFilter(requestCtx *model.FrameRequestContext, items []*model.FrameItem) []*model.FrameItem {
	result := make([]*model.FrameItem, 0, len(items))

	lowPluginVersion := !version.Compare(requestCtx.GetBizContext().ClientVersion, f.FeedRootPluginVersion)
	lowPrivateMsgVersion := !version.Compare(requestCtx.GetBizContext().ClientVersion, f.PrivateMessageMinVersion)

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil || bizItem.Creative == nil {
			continue
		}

		if lowPluginVersion && f.isNoPluginRelation(bizItem.Creative.ContentPluginRelation) {
			continue
		}
		if lowPrivateMsgVersion && slices.Contains(bizItem.Creative.ContentPluginCategory, f.PrivateMessagePluginType) {
			continue
		}

		result = append(result, item)
	}
	return result
}

func (f *PluginRelationFilterV2) isNoPluginRelation(relations []string) bool {
	return len(relations) == 0 || (len(relations) == 1 && relations[0] == f.NoPluginRelation)
}

func (f *PluginRelationFilterV2) canDeliverConditionalPlugin(ctx context.Context, creativeID int64) (bool, error) {
	costData, err := f.CreativeCostKV.Get(ctx, creativeID)
	if err != nil {
		return false, err
	}
	if costData == nil || costData.AppCost < f.PCConditionalPluginStartCost {
		return false, nil
	}

	costRate := f.PCConditionalPluginCostProp
	if costData.AppConv > 0 && costData.PcConv > 0 && costData.PcCost > 0 && costData.AppCost > 0 {
		costRate = (costData.AppCost / float64(costData.AppConv)) / (3 * (costData.PcCost / float64(costData.PcConv)))
	}
	return costData.PcCost/costData.AppCost <= costRate, nil
}
