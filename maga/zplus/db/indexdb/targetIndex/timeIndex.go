package targetindex

import "time"

type WeekdayHour [7]uint32

var emptyWeekdayHour = WeekdayHour{}

func (w WeekdayHour) IsEmpty() bool {
	return w == emptyWeekdayHour
}

func (w WeekdayHour) Contains(other WeekdayHour) bool {
	for i, hour := range w {
		if hour&other[i] != other[i] {
			return false
		}
	}
	return true
}

func (w WeekdayHour) ContainsTime(t time.Time) bool {
	return w[t.Weekday()]&(1<<t.Hour()) != 0
}

func (w WeekdayHour) Flat() []uint32 {
	result := make([]uint32, 0, 7*24/2)
	for i, hours := range w {
		for hour := 0; hour < 24; hour++ {
			if hours&(1<<hour) != 0 {
				result = append(result, weekdayHourToUint32(time.Weekday(i), hour))
			}
		}
	}
	return result
}

func weekdayHourToUint32(weekday time.Weekday, hour int) uint32 {
	return 1<<(24+weekday) | 1<<(hour%24)
}
