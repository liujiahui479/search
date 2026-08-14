package deliverfrequencydb

const (
	DeliverFrequencyTypeProduct  = 1
	DeliverFrequencyTypeCreative = 2
)

const (
	GroupUnion  = "g10005"
	GroupMobile = "g26q2"
	GroupPC     = "gpc"
)

type Strategy struct {
	Interval int `json:"interval_second"`
	Times    int `json:"times"`
	Maxtime  int64
}

type DeliverFrequency struct {
	Product  map[string]*Strategy `json:"product"`
	Creative *Strategy            `json:"creative"`
}
