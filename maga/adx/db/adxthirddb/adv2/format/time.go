package format

import (
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	T1M  = time.Minute
	T1H  = time.Hour
	T24H = time.Hour * 24
)

const (
	justNow         = "刚刚"
	minuteSuffix    = " 分钟前"
	hourSuffix      = " 小时前"
	yesterdayPrefix = "昨天 "
)

func formatDuration(data int64, suffix string) *string {
	return typeconv.ToPointer(strconv.FormatInt(data, 10) + suffix)
}

func formatYesterday(hour int, minute int) *string {
	return typeconv.ToPointer(fmt.Sprintf("%s%02d:%02d", yesterdayPrefix, hour, minute))
}

func formatDate(month int, day int) *string {
	return typeconv.ToPointer(fmt.Sprintf("%02d-%02d", month, day))
}

func GetCreateTimeText(now time.Time, create int64) *string {
	ctm := time.Unix(create, 0).In(time.FixedZone("CST", 8*60*60))
	sub := now.Sub(ctm)
	yesterday := now.Add(-T24H)

	switch {
	case create <= 0 || now.Before(ctm) || sub <= T1M:
		return typeconv.ToPointer(justNow)
	case sub > T1M && sub <= T1H:
		return formatDuration(int64(sub/time.Minute), minuteSuffix)
	case sub > T1H && sub <= T24H:
		return formatDuration(int64(sub/time.Hour), hourSuffix)
	case yesterday.Year() == ctm.Year() && yesterday.Month() == ctm.Month() && yesterday.Day() == ctm.Day():
		return formatYesterday(ctm.Hour(), ctm.Minute())
	}
	return formatDate(int(ctm.Month()), ctm.Day())
}
