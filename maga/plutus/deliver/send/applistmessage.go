package send

type NewAPPMessage struct {
	NewAppList []string `json:"new_app_list"`

	RequestUID string `json:"request_uid"`
	ChannelID  string `json:"channel_id"`
	PosID      string `json:"pos_id"`

	UA        string `json:"ua"`
	OS        string `json:"os"`
	IMEI      string `json:"imei"`
	AndroidID string `json:"androidid"`
	IDFA      string `json:"idfa"`
	IP        string `json:"ip"`
	IPV4      string `json:"ip_v4"`
	Model     string `json:"model"`

	OSVersion string `json:"os_version"`
	Network   string `json:"network"`
	OAID      string `json:"oaid"`
	MemberID  string `json:"member_id"`
	CAID      string `json:"caid"`
	CAID2     string `json:"caid2"`

	ClientID      string `json:"client_id"`
	UserTrackID   string `json:"user_track_id"`
	AdZoneID      string `json:"ad_zone_id"`
	ClientVersion string `json:"client_version"`
	ScreenHeight  string `json:"screen_height"`
	ScreenWidth   string `json:"screen_width"`
	DeviceType    string `json:"device_type"`
	Manufacturer  string `json:"manufacturer"`
	OperatorType  string `json:"operator_type"`
	ClientCode    string `json:"client_code"`
	OneID         string `json:"oneid"`
}
