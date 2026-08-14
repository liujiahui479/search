package item

type Billing struct {
	BidPrice                  float64
	PremiumBidPrice           float64
	Cost                      float64
	OcpcResult                *OcpcPredictResult
	NobidData                 *NobidData
	OcpcBid                   float64
	OcpcConvPirce             float64
	OcpcBf                    float64
	OcpcSecondStage           bool
	EnableSearchUniversalOcpc bool
	OcpcCostType              int8
	ClBid                     float64 `json:"cl_bid"`
	JPCost                    float64 `json:"accurate_cost"`
	PrerankBidPrice           float64 `json:"prerank_bid_price"`
	SearchAdvertiseType       int8
}
