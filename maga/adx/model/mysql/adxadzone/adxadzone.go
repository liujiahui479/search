package adxadzone

import (
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

type AdxAdZone struct {
	ID              int64    `json:"id"`
	ZoneID          int64    `json:"zoneID"`
	Price           int64    `json:"price"`
	AndroidPrice    int64    `json:"android_price"`
	FreqInterval    int64    `json:"freq_interval"`
	DspFreqInterval int64    `json:"dsp_freq_interval"`
	Templates       []int64  `json:"templates"`
	BlackCates      []string `json:"blackCates"`
	Status          int8     `json:"status"`
	Info            *Info    `json:"info"`
}

func (a *AdxAdZone) GetFrequencyInterval() int64 {
	if a == nil {
		return 0
	}
	return a.FreqInterval
}

func (a *AdxAdZone) IsImpressionBudget() bool {
	return adzone.AdZoneID(a.ZoneID) == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH
}

func (a *AdxAdZone) GetBidFloorPrice(platform int64) int64 {
	if a == nil {
		return 0
	}
	if platform == modelContext.PlatformTypeAndroid {
		return a.AndroidPrice
	}
	return a.Price
}
