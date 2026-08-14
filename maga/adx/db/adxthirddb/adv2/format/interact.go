package format

import (
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	N1K     = 1000
	N1W     = 10000
	N10W    = 100000
	N100W   = 1000000
	N1000W  = 10000000
	N10000W = 100000000
)
const (
	clickNumSuffix = " 万浏览"
)

func formatClickNum(num string) *string {
	return typeconv.ToPointer(num + clickNumSuffix)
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
func ParseClickCnt(num int64) *string {
	switch {
	case num < N1W:
		return nil
	case num < N10W:
		return formatClickNum(clickNumByW(num))
	case num < N100W:
		return formatClickNum(clickNumByInterval(num, N1W))
	case num < N1000W:
		return formatClickNum(clickNumByInterval(num, N10W))
	case num < N10000W:
		return formatClickNum(clickNumByInterval(num, N100W))
	default:
		return formatClickNum("9999")
	}
}
