package context

type NegativeDisincline struct {
	Counter          int64 `json:"counter"`
	LastFeedbackTime int64 `json:"last_feedback_time"`
}

type NegativeIrrelevant struct {
	Threshold        float64 `json:"threshold"`
	LastFeedbackTime int64   `json:"last_feedback_time"`
}

type NegativeFeedbackData struct {
	Creative   map[int64]int64               `json:"creative"`
	Product    map[int64]int64               `json:"product"`
	Disincline map[int64]*NegativeDisincline `json:"disincline"`
	Irrelevant *NegativeIrrelevant           `json:"irrelevant"`
}
