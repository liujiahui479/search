package text

import (
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	N10     = 10
	N50     = 50
	N100    = 100
	N200    = 200
	N1K     = 1000
	N1W     = 10000
	N10W    = 100000
	N100W   = 1000000
	N1000W  = 10000000
	N10000W = 100000000
)

const (
	S300   = 300
	S600   = 600
	S900   = 900
	S1800  = 1800
	S3600  = 3600
	S5400  = 5400
	S7200  = 7200
	S14400 = 14400
	S21600 = 21600
	S30600 = 30600
	S43200 = 43200
	S86400 = 86400
)

const (
	T10M = time.Minute * 10
	T1H  = time.Hour
	T24H = time.Hour * 24
	T7D  = time.Hour * 24 * 7
)

const (
	clickNumSuffix  = " 万浏览"
	justNow         = "刚刚"
	minuteSuffix    = " 分钟前"
	hourSuffix      = " 小时前"
	yesterdayPrefix = "昨天 "
	weekAgo         = "一周前 "
)

const offset = 8 * 60 * 60

func ClickNum(num int64) *string {
	switch {
	case num < N1W:
		return nil
	case num >= N1W && num < N10W:
		return formatClickNum(clickNumByW(num))
	case num >= N10W && num < N100W:
		return formatClickNum(clickNumByInterval(num, N1W))
	case num >= N100W && num < N1000W:
		return formatClickNum(clickNumByInterval(num, N10W))
	case num >= N1000W && num < N10000W:
		return formatClickNum(clickNumByInterval(num, N100W))
	case num >= N10000W:
		return formatClickNum("9999")
	}
	return nil
}

func CreateTimeBy10(now time.Time, create int64) *string {
	if create < now.Add(-T7D).Unix() {
		return typeconv.ToPointer(weekAgo)
	} else {
		return CreateTime(now, create)
	}
}

func CreateTime(now time.Time, create int64) *string {
	ctm := time.Unix(create, 0).In(time.FixedZone("CST", offset))
	sub := now.Sub(ctm)
	yesterday := now.Add(-T24H)

	switch {
	case create <= 0 || now.Before(ctm) || sub <= T10M:
		return typeconv.ToPointer(justNow)
	case sub > T10M && sub <= T1H:
		return formatDuration(int64(sub/time.Minute), minuteSuffix)
	case sub > T1H && sub <= T24H:
		return formatDuration(int64(sub/time.Hour), hourSuffix)
	case yesterday.Year() == ctm.Year() && yesterday.Month() == ctm.Month() && yesterday.Day() == ctm.Day():
		return formatYesterday(ctm.Hour(), ctm.Minute())
	}
	return formatDate(int(ctm.Month()), ctm.Day())
}

func clickNumByW(num int64) string {
	w := num / N1W
	k := (num - w*N1W) / N1K
	if k == 0 {
		return strconv.FormatInt(w, 10)
	}
	return fmt.Sprintf("%d.%d", w, k)
}

func clickNumByInterval(num int64, inter int64) string {
	return strconv.FormatInt(num/inter*inter/N1W, 10)
}

func formatClickNum(num string) *string {
	return typeconv.ToPointer(num + clickNumSuffix)
}

func formatDuration(data int64, suffix string) *string {
	return typeconv.ToPointer(strconv.FormatInt(data, 10) + suffix)
}

func formatYesterday(hour int, minute int) *string {
	return typeconv.ToPointer(fmt.Sprintf("%s%02d:%02d", yesterdayPrefix, hour, minute))
}

func formatDate(month int, day int) *string {
	return typeconv.ToPointer(fmt.Sprintf("%02d-%02d", month, day))
}
