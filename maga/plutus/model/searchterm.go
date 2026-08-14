package model

type SearchTerm struct {
	Term   string  `json:"term"`
	Source string  `json:"source"`
	Score  float64 `json:"match_score"`
}
