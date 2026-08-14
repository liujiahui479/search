package dream

type Config struct {
	CTR         float64 `json:"ctr"`
	CVR         float64 `json:"cvr"`
	MinClick    int64   `json:"min_click"`
	MinCtrView  int64   `json:"min_ctr_view"`
	MinCVR      float64 `json:"min_cvr"`
	MaxCVR      float64 `json:"max_cvr"`
	MinCtr      float64 `json:"min_ctr"`
	MaxCtr      float64 `json:"max_ctr"`
	MinCtrClick int64   `json:"min_ctr_click"`
	MinActivate int64   `json:"min_activate"`
	TuneupCTR   float64 `json:"tuneup_ctr"`
	TuneupCVR   float64 `json:"tuneup_cvr"`
	DownloadCTR float64 `json:"download_ctr"`
	DownloadCVR float64 `json:"download_cvr"`
}
