package creativedb

type APPInfo struct {
	Name              string `json:"name"`
	AppVersion        string `json:"app_version"`
	Developer         string `json:"developer"`
	DescriptionURL    string `json:"app_description_url"`
	AppPrivacyURL     string `json:"app_privacy_url"`
	AppPermissionsURL string `json:"app_permissions_url"`

	Score       float64 `json:"score"`
	DownloadNum int64   `json:"down_num"`
	VoteupNum   int64   `json:"voteup_num"`
}
