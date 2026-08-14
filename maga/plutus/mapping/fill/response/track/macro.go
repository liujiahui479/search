package track

const (
	DefaultOriginal      = "__ORIGINAL__"
	DefaultOS            = "__OS__"
	DefaultIMEI          = "__IMEI__"
	DefaultAndroid       = "__ANDROIDID__"
	DefaultIDFA          = "__IDFA__"
	DefaultIP            = "__IP__"
	DefaultIPV6          = "__IPV6__"
	DefaultUA            = "__UA__"
	DefaultSessionID     = "__SESSIONID__"
	DefaultRequestID     = "__REQUESTID__"
	DefaultWIKI          = "__WIKI__"
	DefaultCallBack      = "__CALLBACK__"
	DefaultCreative      = "__CREATIVE__"
	DefaultZhihuCreative = "__ZCREATIVE__"
	DefaultCampaign      = "__CAMPAIGN__"
	DefaultAdZone        = "__ADZONE__"
	DefaultZhihuAD       = "__ZAD__"
	DefaultDeepLink      = "__DEEPLINK__"
	DefaultOAID          = "__OAID__"
	DefaultOAIDMD5       = "__OAID_MD5__"
	DefaultCAID          = "__CAID__"
	DefaultCAIDVersion1  = "__CAID_VER1__"
	DefaultCAIDVersion2  = "__CAID_VER2__"
	DefaultLanding       = "__LANDING__"
	DefaultMemberHashID  = "__MEMBERHASHID__"
	DefaultAdID          = "__ADID__"
	DefaultAdvertiser    = "__ADVERTISER__"
	DefaultModel         = "__MODEL__"
	DefaultOSVersion     = "__OS_VERSION__"
)

const (
	TanxIDFA = DefaultIDFA
	TanxIMEI = DefaultIMEI
)

const (
	MiaoZhenOS   = DefaultOS
	MiaoZhenIP   = DefaultIP
	MiaoZhenIDFA = DefaultIDFA
	MiaoZhenIMEI = DefaultIMEI
	MiaoZhenCAID = DefaultCAID
)

type ReplaceType int64

const (
	ReplaceTypeImpression = 1
	ReplaceTypeView       = 2
	ReplaceTypeClick      = 3
	ReplaceTypeLandingURL = 4
	ReplaceTypeDeepURL    = 5
	ReplaceTypeCallback   = 6
)

const (
	SecondOfDay    = 86400
	SecondOf12Hour = 43200
	SecondOf8Hour  = 28800
	SecondOf6Hour  = 21600
	SecondOf4Hour  = 14400
	SecondOfHour   = 3600
)

const randBase = 100

const WechatSmallRoutinePrefix = "zhihu2wechat://gotowechat?"

const (
	impressionRankConvRate = 0.00012
	impressionCPMPercent   = 50
)

func ExtraConversionTracksKeyAndET() map[string]string {
	return map[string]string{
		"video_clickplay": "video_clickplay",
		"video_pause":     "video_pause",
		"video_play25":    "video_play25",
		"video_play50":    "video_play50",
		"video_play75":    "video_play75",
		"video_play100":   "video_play100",
	}
}

const CallbackKeyInExtraConversionTracks = "call_back"

type Callback struct {
	URL string
}

type ServerConfig struct {
	Port               string
	SentryDsn          string
	Adserver           string
	SlowLogTime        int
	NewTrackBaseURL    string
	RequestLogTopic    string
	RequestLogLocal    bool
	Callback           Callback
	Web                bool
	Parameters         string
	StatsdAddress      string
	BidLogSamplingRate int64
}

type URLParameter struct {
	Key   string
	Value string
}

type S2STrackConfig struct {
	DefaultParm []URLParameter
	HostParm    map[string][]URLParameter
}

func copyMap(data map[string]string) map[string]string {
	cp := make(map[string]string, len(data))
	for k, v := range data {
		cp[k] = v
	}
	return cp
}
