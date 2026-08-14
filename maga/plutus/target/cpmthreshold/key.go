package cpmthreshold

const (
	zoneCPMThreshold = "%s.target.zone.%d.cpm.%d.count"
)

type brushBidFloorConfig struct {
	MinBrushNum int64   `json:"min_brush_num"`
	MaxBrushNum int64   `json:"max_brush_num"`
	BidFloor    float64 `json:"bid_floor"`
}
