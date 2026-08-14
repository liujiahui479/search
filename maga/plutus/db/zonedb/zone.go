package zonedb

type Zone struct {
	ID                 int64   `db:"zone_id,primary"`
	CpcBidFloor        float64 `db:"bid_floor"`
	CpmBidFloor        float64 `db:"cpm_bid_floor,optional"`
	OCPCSecondBidFloor float64 `db:"ocpc_second_bid_floor,optional"`
	OCPMSecondBidFloor float64 `db:"ocpm_second_bid_floor,optional"`
	Status             int32   `db:"status,optional"`
	ZoneName           string  `db:"zone_name"`
}
