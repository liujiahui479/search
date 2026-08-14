package plugindomainfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type WechatPcCostFilter struct {
	*filter.TelemetryFilter
}

func NewWechatPcCostFilter(
	name string,
	config map[string]string,
) *WechatPcCostFilter {
	filter := &WechatPcCostFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}

	filter.TelemetryFilterFunc = filter.Filter
	return filter
}

func (f *WechatPcCostFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *WechatPcCostFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if !user.GetBizUser().DeviceInfo.IsPcRequest() {
		return items, nil
	}

	newItems := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if !zplusItem.ZplusItem2(item.GetBizItem().Pandora).Creative.IsWechatPluginDomain() {
			newItems = append(newItems, item)
		}
	}
	return newItems, nil
}
