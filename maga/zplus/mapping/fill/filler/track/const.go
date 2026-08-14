package track

const (
	EncryptClick           string = "CjEEKVQqOSuIYIdBvEo7Wg=="
	EncryptImpression      string = "CjEEI1UzKCU9VjsIXwyIzIulhGWC"
	EncryptDebugImpression string = "CjEELl0hLycRTD8XQzU_QwIqV_9hpCNYfyxv"
	EncryptView            string = "CjEEPFEmLWm8-o_znDYB"
	EncryptViewX           string = "CjEEPFEmLR820zpS4V8L1jE="
	EncryptValidTouch      string = "CjEEPFkvMyQRUT0SUjjPgwqNSpceEg=="
	EncryptConversion      string = "CjEEKVctLCU8VjsIX1u2KBLeP1SB"
	EncryptDeliverX        string = "CjEELl0vMzYrVw0fll1t8qj4XUE="
	EncryptClose           string = "CjEEKVQsKSUfy894zJfb6A=="
	EncryptFeedInfo        string = "CjEELF0mPh8nSzQIRYVahjjLuoY="
	EncryptVideoPlay       string = "CjEEPFEnPy8RVT4GSP2lJbJWhW_G"

	FtEncryptDeliverX string = "CjEELEwcPiUiTCQCQw80crjT6e33cm8="
	FtEncryptFeedInfo string = "CjEELEwcPCUrQQ0OXzYjut2sgUftryE="
)

const (
	MacroMixInfo          string = "__MIX__INFO__"
	MacroImageStyle       string = "__IMAGE_STYLE__"
	MacroIsThreeImage     string = "__IS_THREE_IMAGE__"
	MacroIsCost           string = "__COST__"
	MacroZPlusProductType string = "__ZPT__"
	MacroCreativeMixID    string = "__CMIXID__"
)

const urlDefinitionPrefix = "__"

const (
	aLiUdAgentID = 532318
)

const (
	DefaultOriginal      = "__ORIGINAL__"
	DefaultOS            = "__OS__"
	DefaultIMEI          = "__IMEI__"
	DefaultAndroid       = "__ANDROIDID__"
	DefaultIDFA          = "__IDFA__"
	DefaultIP            = "__IP__"
	DefaultIPV4          = "__IPV4__"
	DefaultUA            = "__UA__"
	DefaultSessionID     = "__SESSIONID__"
	DefaultWIKI          = "__WIKI__"
	DefaultCallBack      = "__CALLBACK__"
	DefaultCreative      = "__CREATIVE__"
	DefaultZhihuCreative = "__ZCREATIVE__"
	DefaultCampaign      = "__CAMPAIGN__"
	DefaultAdZone        = "__ADZONE__"
	DefaultZhihuAD       = "__ZAD__"
	DefaultDeepLink      = "__DEEPLINK__"
	DefaultOAID          = "__OAID__"
	DefaultLanding       = "__LANDING__"
	DefaultMemberHashID  = "__MEMBERHASHID__"
	DefaultRequestID     = "__REQUESTID__"
	DefaultCaid          = "__CAID_VER1__"
	DefaultCaid2         = "__CAID_VER2__"
	DefaultCaidMix       = "__CAID__"
	DefaultAdvertiserID  = "__ADVERTISER_ID__"
	DefaultContentID     = "__CONTENT_ID__"
	DefaultContentType   = "__CONTENT_TYPE__"
)

const (
	apolloKeyShieldIdfaAdvertiserIDs = "shield_idfa_advertiser_ids"
	bootAdvertisersConfKey           = "bootAdvertisersConfKey"
)

const (
	TanxIDFA       = DefaultIDFA
	TanxIMEI       = DefaultIMEI
	TanxCallBack   = DefaultCallBack
	TanxCAMPAIGNID = "__CAMPAIGN_ID__"
	TanxAID        = "__AID__"
	TanxCID        = "__CID__"
	TanxREQUESTID  = "__REQUEST_ID__"
	TanxADVID      = "__ADV_ID__"
)

const (
	MiaoZhenOS        = DefaultOS
	MiaoZhenIP        = DefaultIP
	MiaoZhenIDFA      = DefaultIDFA
	MiaoZhenIMEI      = DefaultIMEI
	MiaoZhenRequestID = DefaultRequestID
	MiaoZhenCallBack  = DefaultCallBack
)

const (
	CallBackSchema = "https"
	CallBackDomain = "sugar.zhihu.com"
	CallBackSI     = "__SESSIONID__"
	CallBackZID    = "__ZONEID__"
	CallBackAID    = "__ADID__"
	CallBackCID    = "__CREATIVEID__"
	CallBackEvent  = "__EVENTTYPE__"
	CallBackValue  = "__EVENTVALUE__"
	CallBackTS     = "__TIMESTAMP__"
	CallBackCBED   = "__CBED__"
)

const (
	TrackTyeView            = 1
	TrackTyeViewX           = 2
	TrackTyeClick           = 3
	TrackTyeDeliverX        = 4
	TrackTyeImpression      = 5
	TrackTyeConversion      = 6
	TrackTyeVideo           = 7
	TrackTyeClose           = 8
	TrackTyeEndpoint        = 9
	TrackTyeDebugImpression = 10
	TrackTyeDebug           = 11
)

const (
	NetworkTypeDefault string = "0"
	NetworkTypeWIFI    string = "wifi"
	NetworkType2G      string = "2g"
	NetworkType3G      string = "3g"
	NetworkType4G      string = "4g"
)

const (
	validFillMinCtr = 0.04
	validFillMaxCtr = 0.2

	validFillMinRate = 0.3
	validFillMaxRate = 0.5
)

const (
	adTrackLogURIKey        = "ad_track_log_uri"
	adTrackHaProxyLogURIKey = "ad_track_log_haproxy_uri"
	adTrackBidLogURIKey     = "ad_track_bid_haproxy_uri"
)

const (
	adTrackCallbackSchemeConfKey = "ad_track_callback_url"
	plutusCallbackURLConfKey     = "plutus_callback_url"
)

const maxSegQueryLen = 20
