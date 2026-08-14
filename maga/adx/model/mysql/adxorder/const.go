package adxorder

const (
	PriorityPDB              int64 = 100
	PriorityPlutusElevate    int64 = 91
	PriorityGlory            int64 = 90
	PriorityForBrandBoundary int64 = 60
	PriorityForBidding       int64 = 50
	PriorityGloryBottom      int64 = 3
	PriorityPlutusBottom     int64 = 1
)

const (
	UpstreamPlutus       = "plutus"
	UpstreamPlutusBottom = "plutus_bottom"
	UpstreamZPlus        = "content"
	UpstreamGlory        = "glory"
	UpstreamGloryBottom  = "glory_bottom"
	UpstreamAdxPD        = "adx_pd"
)

const leastTrafficDataLen = 2

const (
	RequestDailyLimitUnset = -1
	DailyLimitUnset        = -1
)

const (
	CostTypeGFP       = 1
	CostTypeGSP       = 2
	CostTypeRandomGSP = 3
)
