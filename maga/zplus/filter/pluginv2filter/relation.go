package pluginv2filter

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/mapslice"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/creativecostdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const (
	vePcCtrlABKey = "ad_algorithm_member:ve_pc_ctrl"
)

type PluginTypeV2Filter struct {
	*filter.TelemetryFilter

	CreativeCostKV db.KV[int64, *creativecostdb.CreativeCost] `inject:"creativeCostKV"`

	PluginTypeBlacklist          map[string]struct{} `config:"pluginTypes"`
	PcConditionalPluginTypes     map[string]struct{} `config:"pcConditionalPluginTypes"`
	PcConditionalPluginStartCost float64             `config:"pcConditionalPluginStartCost"`
	PcConditionalPluginCostProp  float64             `config:"pcConditionalPluginCostProp"`

	PrivateMessageMinVersion string `config:"privateMessageMinVersion"`
	PrivateMessagePluginType string `config:"privateMessagePluginType"`
}

func (f *PluginTypeV2Filter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *PluginTypeV2Filter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if requestCtx.GetBizContext().ZoneID != zone.AdZoneSearch {
		return items, nil
	}

	switch user.GetBizUser().DeviceInfo.PlatformOS {
	case zplusUser.OsMacOS, zplusUser.OsWindows:
		return f.pcFilter(ctx, requestCtx, items)
	default:
		return f.appFilter(ctx, requestCtx, items)
	}
}

func (f *PluginTypeV2Filter) appFilter(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) ([]*model.FrameItem, error) {
	res, err := f.PrivateMessageFilterFunc(ctx, requestCtx, items)
	if err != nil {
		return nil, err
	}

	return res, err
}

func (f *PluginTypeV2Filter) pcFilter(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		if mapslice.ContainsOne(f.PluginTypeBlacklist, bizItem.Creative.ContentPluginCategory) {
			log.Errorf(ctx, "PluginTypeBlacklist filter true %v %s", bizItem.Creative.CreativeID, bizItem.Creative.ContentPluginCategory)
			continue
		}

		if mapslice.ContainsOne(f.PcConditionalPluginTypes, bizItem.Creative.ContentPluginCategory) {
			if !f.canDeliverConditionalPlugin(ctx, requestCtx, bizItem.Creative) {
				continue
			}
		}

		result = append(result, item)
	}
	return result, nil
}

func (f *PluginTypeV2Filter) canDeliverConditionalPlugin(ctx context.Context, requestCtx *model.FrameRequestContext, ci *promotion.Creative) bool {

	costData, err := f.CreativeCostKV.Get(ctx, ci.CreativeID)
	if err != nil || costData == nil {
		return false
	}

	group := f.pcConditionalPluginGroup(requestCtx)

	if f.needPcConditionalPluginStartCost(group) && costData.AppCost < f.PcConditionalPluginStartCost {
		return false
	}
	if !f.needPcConditionalPluginCostCap(group) {
		return true
	}

	costRate := f.defaultPcConditionalPluginCostRate(group)
	if costData.AppConv > 0 && costData.PcConv > 0 && costData.PcCost > 0 {
		costRate = (costData.AppCost / float64(costData.AppConv)) / (f.pcConditionalPluginCostDivisor(group) * (costData.PcCost / float64(costData.PcConv)))
	}

	if costData.AppCost == 0 || costData.PcCost/costData.AppCost > costRate {
		return false
	}

	return true
}

func (f *PluginTypeV2Filter) pcConditionalPluginGroup(requestCtx *model.FrameRequestContext) string {
	return requestCtx.GetCommonContext().AbMap()[vePcCtrlABKey]
}

func (f *PluginTypeV2Filter) needPcConditionalPluginStartCost(group string) bool {
	return group != "1" && group != "2" && group != "3"
}

func (f *PluginTypeV2Filter) needPcConditionalPluginCostCap(group string) bool {
	return group != "3"
}

func (f *PluginTypeV2Filter) defaultPcConditionalPluginCostRate(group string) float64 {
	if group == "2" {
		return 0.5
	}
	return f.PcConditionalPluginCostProp
}

func (f *PluginTypeV2Filter) pcConditionalPluginCostDivisor(group string) float64 {
	if group == "2" {
		return 2
	}
	return 3
}
