package context

import (
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

type FrequencyViewConf struct {
	Window      int
	MaxCount    int
	Enable8     bool
	BoostFactor float64
}

type FrequencyConf struct {
	MaxTime           int
	Common            int
	Interval          int
	ProtogenousCommon int
}

type FrequencyView struct {
	Product     map[int64][]int64
	ProductUUID map[int64][]int64
	Creative    map[int64][]int64
}

const (
	bottomMaxTime    = 86400
	bottomCommon     = 999
	bottomPcInterval = 1800
	bottomZero       = 0
)

func GetBottomFrequency(zoneID int64) *FrequencyConf {

	if zone.IsPcWebZone(zoneID) {
		return &FrequencyConf{
			MaxTime:           bottomMaxTime,
			Common:            bottomCommon,
			Interval:          bottomPcInterval,
			ProtogenousCommon: bottomZero,
		}
	}
	return &FrequencyConf{
		MaxTime:           bottomMaxTime,
		Common:            bottomCommon,
		Interval:          bottomZero,
		ProtogenousCommon: bottomZero,
	}
}
