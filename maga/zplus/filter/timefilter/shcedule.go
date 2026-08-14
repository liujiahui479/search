package timefilter

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type ScheduleFilter struct {
	*filter.TelemetryFilter
}

func NewScheduleFilter(name string, config map[string]string) *ScheduleFilter {
	f := &ScheduleFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *ScheduleFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

const weekDayCoefficient = 100

func (f *ScheduleFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	now := time.Now()

	timeKey := WeekdayToInt64(now.Weekday())*weekDayCoefficient + int64(now.Hour())

	results := make([]*model.FrameItem, 0, len(items))
	zone := requestCtx.GetBizContext().ZoneID

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		promotion := bizItem.Promotion

		timeMap := promotion.Targeting.TimeMap

		if len(timeMap) == 0 {
			results = append(results, item)
			continue
		}

		if _, ok := timeMap[timeKey]; ok {
			results = append(results, item)
		} else if promotion.EnableIntelligentTime() {
			results = append(results, item)
			bizItem.GetBusiness().DeliverLogInfo.BreakTime = 1
			bizItem.GetBusiness().DeliverLogInfo.IntelligentTarget = "time"
			statsd.Increment(fmt.Sprintf(intelligentTime, zone, item.GetBizItem().CreativeID))
		}
	}

	return results, nil
}
