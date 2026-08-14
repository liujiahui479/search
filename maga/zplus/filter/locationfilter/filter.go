package locationfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"

	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	limited "git.in.zhihu.com/ad-engine/zplus/limited/limited_thesis"

	"git.in.zhihu.com/go/base/redis"
)

type LocationFilter struct {
	*filter.TelemetryFilter

	LimitedThesis *limited.LimitedThesis
	Redis         redis.Client `inject:"redis"`
}

func NewLocationFilter(name string, config map[string]string, limitedThesis *limited.LimitedThesis) *LocationFilter {
	f := &LocationFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		LimitedThesis:   limitedThesis,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *LocationFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	f.LimitedThesis = limited.NewLimitedThesis(f.Redis)
	return f, nil
}

func (f *LocationFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))

	bizCtx := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	area := user.GetBizUser().Area
	liveArea := user.GetBizUser().LiveArea

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if f.LimitedThesis != nil {
			creative := bizItem.Creative
			if f.LimitedThesis.IsLimitedThesisContentRegion(ctx, &limited.LimitedThesisParams{
				ContentType: creative.ContentType,
				ContentID:   creative.ContentID,
				Area:        area,
				LiveArea:    liveArea,
				TimeUnix:    bizCtx.RequestTime.Unix(),
			}) {
				continue
			}
		}

		pt := bizItem.Promotion
		areaTarget := pt.AreaTarget.Area
		liveAreaTarget := pt.AreaTarget.LiveArea

		if len(areaTarget) == 0 && len(liveAreaTarget) == 0 {
			results = append(results, item)
			continue
		}

		if len(areaTarget) > 0 && len(area) > 0 && promotion.ContainCity(areaTarget, area) {
			results = append(results, item)
			continue
		}

		if len(liveAreaTarget) > 0 && len(liveArea) > 0 && promotion.ContainCity(liveAreaTarget, liveArea) {
			results = append(results, item)
			continue
		}
	}

	return results, nil
}
