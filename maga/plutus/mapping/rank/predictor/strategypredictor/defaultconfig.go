package strategypredictor

type Config struct {
	CTR float64 `json:"ctr"`
	CVR float64 `json:"cvr"`

	FeatureCVRSwitch int     `json:"feature_cvr_switch"`
	MinCVR           float64 `json:"min_cvr"`
	MaxCVR           float64 `json:"max_cvr"`
	MinClick         int64   `json:"min_click"`
	MinActivate      int64   `json:"min_activate"`
	MinCtr           float64 `json:"min_ctr"`
	MinCtrView       int64   `json:"min_ctr_view"`
	MinCtrClick      int64   `json:"min_ctr_click"`
}

const (
	qaHistory = "%s.rank.predictor.qa.%d.%s.count"
)
