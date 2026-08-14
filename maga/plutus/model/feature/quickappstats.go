package feature

const (
	FieldView                            = "view"
	FieldClick                           = "click"
	FieldQuickArouseRequest              = "quick_arouse_request"
	FieldQuickArouseSuccess              = "quick_arouse_success"
	FieldLastViewTimeStamp               = "last_view_time_stamp"
	FieldLastClickTimeStamp              = "last_click_time_stamp"
	FieldLastQuickArouseRequestTimeStamp = "last_quick_arouse_request_time_stamp"
	FieldLastQuickArouseSuccessTimeStamp = "last_quick_arouse_success_time_stamp"
)

var StatsFeatureFields = []string{FieldView, FieldClick, FieldQuickArouseRequest, FieldQuickArouseSuccess, FieldLastViewTimeStamp, FieldLastClickTimeStamp, FieldLastQuickArouseRequestTimeStamp, FieldLastQuickArouseSuccessTimeStamp}

type StatsFeature struct {
	View                            int64 `json:"view"`
	Click                           int64 `json:"click"`
	QuickArouseRequest              int64 `json:"quick_arouse_request"`
	QuickArouseSuccess              int64 `json:"quick_arouse_success"`
	LastViewTimeStamp               int64 `json:"last_view_time_stamp"`
	LastClickTimeStamp              int64 `json:"last_click_time_stamp"`
	LastQuickArouseRequestTimeStamp int64 `json:"last_quick_arouse_request_time_stamp"`
	LastQuickArouseSuccessTimeStamp int64 `json:"last_quick_arouse_success_time_stamp"`
}
