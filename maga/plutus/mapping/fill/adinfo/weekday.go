package adinfo

import "time"

const (
	FixedZoneBeiJing = "beijing"
	FixedZoneOffset  = 8 * 60 * 60
)

const (
	UnknownDay int64 = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func WeekDay(t time.Time) int64 {
	switch t.In(time.FixedZone(FixedZoneBeiJing, FixedZoneOffset)).Weekday() {
	case time.Monday:
		return Monday
	case time.Tuesday:
		return Tuesday
	case time.Wednesday:
		return Wednesday
	case time.Thursday:
		return Thursday
	case time.Friday:
		return Friday
	case time.Saturday:
		return Saturday
	case time.Sunday:
		return Sunday
	}
	return UnknownDay
}
