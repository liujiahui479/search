package platformfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type PlatformFilter struct {
	*filter.TelemetryFilter
}

func NewPlatformFilter(name string, config map[string]string) *PlatformFilter {
	f := &PlatformFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *PlatformFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *PlatformFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if !user.GetBizUser().DeviceInfo.IsPcRequest() {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.DocID.DocType == content.DocType_Pin {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}
