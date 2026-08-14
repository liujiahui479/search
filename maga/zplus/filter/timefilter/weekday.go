package timefilter

import "time"

const sunday = 7

func WeekdayToInt64(weekday time.Weekday) int64 {
	if weekday == time.Sunday {
		return sunday
	}
	return int64(weekday)
}
