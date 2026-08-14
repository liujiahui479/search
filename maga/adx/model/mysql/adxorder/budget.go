package adxorder

type Budget struct {
	StartTime int64        `json:"start_time"`
	EndTime   int64        `json:"end_time"`
	Amount    int64        `json:"amount"`
	ThirdSupp []*ThirdSupp `json:"third_supp"`
}

type ThirdSupp struct {
	Source string `json:"source"`
	Amount int64  `json:"amount"`
}
