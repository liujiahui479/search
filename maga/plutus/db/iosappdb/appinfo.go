package iosappdb

type IOSAppInfo struct {
	Score   *float64 `json:"score,omitempty"`
	Comment *int64   `json:"-"`
}
