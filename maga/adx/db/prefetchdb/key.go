package prefetchdb

import adx_item "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"

const defaultExpire = 6 * 60 * 60
const defaultCleanPeriod = 60 * 20

type Key struct {
	DspID  int64
	ZoneID int64
}

type creative struct {
	timestamp int64
	creative  *adx_item.Creative
}
