package adxorder

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type DetailBudget struct {
	BudgetPerDay map[string]int64 `json:"budget_per_day"`
	StartHour    *int64           `json:"start_hour"`
	EndHour      *int64           `json:"end_hour"`
}

func (d *DetailBudget) getBudget(now time.Time) *int64 {
	if d == nil {
		return nil
	}

	hour := int64(now.Hour())
	if d.StartHour != nil && hour < typeconv.ToValue(d.StartHour) {
		return typeconv.ToPointer(int64(0))
	}

	if d.EndHour != nil && hour > typeconv.ToValue(d.EndHour) {
		return typeconv.ToPointer(int64(0))
	}

	dateStr := now.Format("2006-01-02")
	if budget, ok := d.BudgetPerDay[dateStr]; ok {
		return typeconv.ToPointer(budget)
	}
	return typeconv.ToPointer(int64(0))
}
