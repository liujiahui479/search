package creativecostdb

const (
	maxCreativesCount             = 10000
	creativePagesize              = 500
	syncIntervalSeconds           = 180
	synIntervalRandSeconds        = 20
	costGroupLen                  = 4
	creativeOcpcCostKey    string = "ad-zp:creative:%s:%d"
)

var costFields = []string{"cost_pc", "cost_app", "conv_pc", "conv_app"}

type CreativeCost struct {
	PcCost  float64
	AppCost float64
	PcConv  int64
	AppConv int64
}
