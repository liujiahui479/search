package downloadfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

type DownloadFilter struct {
	*filter.TelemetryFilter
}

func (f *DownloadFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *DownloadFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if !zone.IsMIconZone(requestCtx.GetBizContext().ZoneID) {
		return items, nil
	}

	if requestCtx.GetBizContext().Headers["device_source"] == "oneid" {
		return items, nil
	}
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		if !slices.Contains([]string{creativedb.TargetTypeAndroid, creativedb.TargetTypeIOS}, plutusModel.GetIndexAd(ctx, item).GetTargetType()) {
			ret = append(ret, item)
		}
	}
	return ret, nil
}
