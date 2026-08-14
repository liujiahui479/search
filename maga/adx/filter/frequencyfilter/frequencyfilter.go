package frequencyfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: filter
type FrequencyFilter struct {
	*filter.TelemetryFilter

	Redis redis.Client `inject:"rdb"`
}

func (f *FrequencyFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *FrequencyFilter) Filter(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	modelCtx := reqCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	userID := f.getUserID(user)
	var zoneInterval int64
	adxAdZone := adxContext.AdxContext(modelCtx.Pandora).AdxAdZone
	if adxAdZone != nil {
		zoneInterval = adxAdZone.GetFrequencyInterval()
	}
	if zoneInterval == 0 {
		return items, nil
	}
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !adxIt.IsFilter() || adxIt.IsGloryPDB() {
			continue
		}
		key := f.freqKey(adxIt, userID)
		count, err := f.Redis.Get(ctx, key).Int64()
		if err == nil && count > 0 {
			adxIt.Reason = adxItem.ThirdFrequency
			continue
		}
	}
	return items, nil
}

func (f *FrequencyFilter) freqKey(adxIt *adxItem.Item, userID string) string {
	return fmt.Sprintf("rtbfreq:%s:%d:%s", userID, adxIt.AdxDsp.ID, typeconv.ToValue(adxIt.Creatives[0].ThirdCreativeID))
}

func (f *FrequencyFilter) getUserID(user *model.FrameUser) string {
	if user.MemberId() > 0 {
		return fmt.Sprintf("%d", user.MemberId())
	}
	if user.GetBizUser().UserTrackID != "" {
		return user.GetBizUser().UserTrackID
	}
	return ""
}
