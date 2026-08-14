package send

type RequestMessage struct {
	RequestUID     string   `json:"request_uid"`
	ClientID       string   `json:"client_id"`
	UserTrackID    string   `json:"user_track_id"`
	AdZoneID       string   `json:"ad_zone_id"`
	ClientVersion  string   `json:"client_version"`
	ScreenHeight   string   `json:"screen_height"`
	ScreenWidth    string   `json:"screen_width"`
	DeviceType     string   `json:"device_type"`
	Manufacturer   string   `json:"manufacturer"`
	OperatorType   string   `json:"operator_type"`
	ClientCode     string   `json:"client_code"`
	UA             string   `json:"ua"`
	OS             string   `json:"os"`
	IMEI           string   `json:"imei"`
	AndroidID      string   `json:"androidid"`
	IDFA           string   `json:"idfa"`
	IP             string   `json:"ip"`
	IPV4           string   `json:"ip_v4"`
	Model          string   `json:"model"`
	OSVersion      string   `json:"os_version"`
	Network        string   `json:"network"`
	OAID           string   `json:"oaid"`
	MemberID       string   `json:"member_Id"`
	WIFI           string   `json:"wifi"`
	CAID           string   `json:"caid"`
	CAID2          string   `json:"caid2"`
	Gender         string   `json:"gender"`
	Age            string   `json:"age"`
	ZaRequestID    string   `json:"za_request_id"`
	RequestTime    string   `json:"request_time"`
	SourceZoneID   string   `json:"source_zone_id"`
	ChannelID      string   `json:"channel_id"`
	PosID          string   `json:"pos_id"`
	Target         string   `json:"target"`
	DebugInfo      string   `json:"debug_info"`
	OAIDMD5        string   `json:"oaid_md5"`
	IDFAMD5        string   `json:"idfa_md5"`
	APPType        string   `json:"app_type"`
	OneID          string   `json:"oneid"`
	BundleID       string   `json:"bundle_id"`
	ZmSessionID    string   `json:"zm_session_id"`
	InstallPackage []string `json:"install_package"`
}

type CreativeMessage struct {
	CreativeID          int64   `json:"creative_id"`
	AdID                int64   `json:"ad_id"`
	CampaignID          int64   `json:"campaign_id"`
	UserID              int64   `json:"user_id"`
	BidType             int64   `json:"bid_type"`
	Bid                 float64 `json:"bid"`
	Price               float64 `json:"price"`
	AdParentID          int64   `json:"ad_parent_id"`
	ProductUID          int64   `json:"product_uid"`
	ProductUUID         int64   `json:"product_uuid"`
	IndustryID          int64   `json:"industry_id"`
	OcpxGoal            int64   `json:"ocpx_goal"`
	OcpcStatus          int64   `json:"ocpc_status"`
	ConversionPrice     int64   `json:"conversion_price"`
	TemplateID          int64   `json:"template_id"`
	Click               int64   `json:"click"`
	AdRelevance         float64 `json:"ad_relevance"`
	IsCost              int64   `json:"is_cost"`
	ImpCount            int64   `json:"imp_count"`
	RankCTR             float64 `json:"rank_ctr"`
	RankCVR             float64 `json:"rank_cvr"`
	RankECPM            float64 `json:"rank_ecpm"`
	RankBidPrice        float64 `json:"rank_bid_price"`
	RankConvRate        float64 `json:"rank_conv_rate"`
	ModelCTR            float64 `json:"model_ctr"`
	ModelCVR            float64 `json:"model_cvr"`
	ModelConvRate       float64 `json:"model_conv_rate"`
	UserControlStatus   int64   `json:"user_control_status"`
	Permillage          int64   `json:"permillage"`
	ProductName         string  `json:"product_name"`
	DeepConversionPrice float64 `json:"deep_conversion_price"`
	PackageName         string  `json:"package_name"`
}

type Message struct {
	RequestMsg  *RequestMessage    `json:"request_msg"`
	CreativeMsg []*CreativeMessage `json:"creative_msg"`
}
