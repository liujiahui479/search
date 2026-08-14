package brushfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type BrushFilter struct {
	*filter.TelemetryFilter
}

func (f *BrushFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *BrushFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	zpCtx := zplusContext.ZplusContext3(requestCtx)

	if !zpCtx.SecondBrush {
		for _, item := range items {
			uniqueId := item.GetCommonItem().GetUniqueId()
			if uniqueId.DocType == content.DocType_Pin {
				continue
			}
			result = append(result, item)
		}
		return result, nil
	}

	return items, nil
}
