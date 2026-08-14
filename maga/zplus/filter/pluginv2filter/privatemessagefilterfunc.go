package pluginv2filter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

func (f *PluginTypeV2Filter) PrivateMessageFilterFunc(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if f.isPrivateMessageVersion(ctx, requestCtx) {
		return items, nil
	}
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if !f.existPrivateMessagePlugin(ctx, requestCtx, item) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (f *PluginTypeV2Filter) isPrivateMessageVersion(ctx context.Context, requestCtx *model.FrameRequestContext) bool {
	return version.Compare(requestCtx.GetBizContext().ClientVersion, f.PrivateMessageMinVersion)
}

func (f *PluginTypeV2Filter) existPrivateMessagePlugin(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	bizItem := zplusItem.ZplusItem3(item)

	if slices.Contains(bizItem.Creative.ContentPluginCategory, f.PrivateMessagePluginType) {
		return true
	}

	return false
}
