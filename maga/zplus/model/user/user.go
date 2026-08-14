package user

import (
	"sync"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/grpc-zrec-feedback/git.in.zhihu.com/pb-go/zrec_feedback/zrec_feedback_proto"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

type User struct {
	UserInterest *Interest

	Features *FeatureSet

	Feedback *UserFeedback

	Value *UserValue

	HistoryData *HistoryData

	UserEquipmentInfo *UserEquipment

	AbID AbID
}

type UserFeedback struct {
	UserAuthorNegativeInfo      string              `json:"negativeAuthorInfo"`
	UserProductNameNegativeInfo string              `json:"negativeProductNameInfo"`
	UserRealtimeFeedbackAuthor  map[int64]struct{}  `json:"realtime_feedback_author"`
	UserRealtimeFeedbackProduct map[string]struct{} `json:"realtime_feedback_product"`
	UserRealtimeFeedbackUID     map[int64]struct{}  `json:"realtime_feedback_uid"`
	UserFeedbackIndustries      map[int64]struct{}  `json:"feedback_industries"`

	UserFeedbackAuthorIDs             map[int64]struct{}                                                `json:"feedback_author_ids"`
	UserFeedbackBlockKeyWords         []string                                                          `json:"feedback_block_keywords"`
	UserFeedbackThemes                map[int64]*zrec_feedback_proto.UninterestedItemInfo               `json:"feedback_themes"`
	UserFeedbackContentThemes         map[int64]struct{}                                                `json:"feedback_content_themes"`
	UserFeedbackInterestWords         map[int64]*zrec_feedback_proto.UninterestedItemInfo               `json:"feedback_interest_words"`
	UserFeedbackContentInterestWords  map[int64]struct{}                                                `json:"feedback_content_interest_words"`
	UserFeedbackFakeContents          map[model.FrameUniqueID]*zrec_feedback_proto.UninterestedDataInfo `json:"feedback_fake_contents"`
	UserFeedbackLowQualityContents    map[model.FrameUniqueID]*zrec_feedback_proto.UninterestedDataInfo `json:"feedback_low_quality_contents"`
	UserFeedbackDislikeContents       map[model.FrameUniqueID]*zrec_feedback_proto.UninterestedDataInfo `json:"feedback_dislike_contents"`
	UserFeedbackDislikeProducts       map[string]*FeedbackZPlusItem                                     `json:"feedback_dislike_products"`
	UserFeedbackRepeatContentIwScores map[int64]float64                                                 `json:"feedback_repeat_content_iw_scores"`
	UserReportContents                map[model.FrameUniqueID]struct{}                                  `json:"report_contents"`
	UserReportProducts                map[string]struct{}                                               `json:"report_products"`
}

type FeatureSet struct {
	UserProfile     []byte
	UserInfo        *feature.UserInfo
	UserTagProfile  *tag_core.ObjectProfile
	UserFeatureInfo *serving.FeatureInfo

	RecEmbedding sync.Map

	SearchEmbedding *serving.PBVector
}

type UserValue struct {
	UserValue        float64     `json:"user_value"`
	UserValueLevel   *LevelParam `json:"user_value_level"`
	UserModelValue   float64     `json:"user_model_value"`
	UserStrongSignal []string    `json:"user_strong_signal"`
}

type HistoryData struct {
	LoadedQueue        *LoadedQueueInfo `json:"loaded_queue_info"`
	LoadedQueueProtect map[string]int   `json:"load_product_queue"`

	DynamicTitle       map[string]struct{}           `json:"dynamic_title"`
	LimitID            map[int64]int64               `json:"limit_id"`
	DeliveredClusterID map[int64]int64               `json:"delivered_cluster_id"`
	DeliveredContent   map[model.FrameUniqueID]int64 `json:"-"`

	UserSeq30                  []*SeqItem          `json:"user_seq_30"`
	UserViewedIndustries       map[int64]struct{}  `json:"viewed_industries"`
	UserViewedProductNames     map[string]struct{} `json:"viewed_product_names"`
	UserViewedProductViewCount map[string]int64    `json:"viewed_product_view_count"`
	UserSpuViewCount           map[int64]int64     `json:"user_spu_view_count"`

	TargetCreatives map[int64]int

	ReportedIndustries []int64
	ClickedAdvertisers []int64
}

type FeedbackZPlusItem struct {
	Timestamp int64
	Count     int64
}

func (f *FeedbackZPlusItem) GetTimestamp() int64 {
	return f.Timestamp
}

func (f *FeedbackZPlusItem) GetCount() int64 {
	return f.Count
}

type SeqItem struct {
	ContentID      int64
	ContentType    string
	CustID         int64
	ZoneID         int64
	Type           string
	EventTimeStamp string
	Theme          string
}

type LoadedQueueInfo struct {
	LoadedQueueMap               map[string]int
	Recent220PageContent         map[string]struct{}
	Recent220PagePlainContentIDs map[string]struct{}
	Recent220PageSimClusterIDs   map[string]struct{}
	Recent1PageSimClusterIDs     map[string]struct{}
	Recent1PageContents          map[string]struct{}
	Recent15MinutesQuestionIDFre map[int64]int64
	Recent8PageQuestionIDs       map[int64]struct{}
	Recent40PageQuestionIDs      map[int64]struct{}
}

type LevelParam struct {
	Name          string  `json:"name"`
	StartTime     *string `json:"start_time"`
	EndTime       *string `json:"end_time"`
	LowThreshold  float64 `json:"low_threshold"`
	HighThreshold float64 `json:"high_threshold"`
	MergeLimit    *int    `json:"merge_limit"`
	PreRankQuota  *int    `json:"pre_rank_quota"`
	RankQuota     *int    `json:"exact_quota"`
	IsBase        bool    `json:"-"`
	IsDrop        bool    `json:"is_drop"`
}

const (
	OsUnset   = 0
	OsIOS     = 1
	OsAndroid = 2
	OsMacOS   = 3
	OsWindows = 4
	OsWPhone  = 5
)

//nolint:stylecheck
const (
	Platform_Unknown      int64 = 0
	Platform_DesktopWeb   int64 = 1
	Platform_TabletWeb    int64 = 2
	Platform_MobileWeb    int64 = 3
	Platform_AndroidPhone int64 = 4
	Platform_AndroidPad   int64 = 5
	Platform_iPhone       int64 = 6
	Platform_iPad         int64 = 7
	Platform_WechatApp    int64 = 8
	Platform_BaiduApp     int64 = 9
	Platform_DesktopWin   int64 = 10
	Platform_DesktopMac   int64 = 11
)

type Device struct {
	Platform int64
	UserIP   string
	DeviceID string
	Os       int64
}

func (d *Device) PlatformToString() string {
	switch d.Platform {
	case Platform_Unknown:
		return "Unknown"
	case Platform_DesktopWeb:
		return "DesktopWeb"
	case Platform_TabletWeb:
		return "TabletWeb"
	case Platform_MobileWeb:
		return "MobileWeb"
	case Platform_AndroidPhone:
		return "AndroidPhone"
	case Platform_AndroidPad:
		return "AndroidPad"
	case Platform_iPhone:
		return "iPhone"
	case Platform_iPad:
		return "iPad"
	case Platform_WechatApp:
		return "WechatApp"
	case Platform_BaiduApp:
		return "BaiduApp"
	case Platform_DesktopWin:
		return "DesktopWin"
	case Platform_DesktopMac:
		return "DesktopMac"
	}

	return ""
}

func (d *Device) IsPcRequest() bool {
	return d.Os == OsMacOS || d.Os == OsWindows
}

type Interest struct {
	TopicIds                     []int64
	UserIndustryIds              []int64
	UserProfile                  []byte
	ColdTopicScores              map[int64]float64
	UserFollowTopicIds           []int64
	LongTermTopicIds             []int64
	RealTimeTopicIds             []int64
	RealZplusTopicIds            []int64
	UserIndustryRealTimeInterest map[int64]float64
	UserIndustryLongInterest     map[int64]float64
}

type AbID struct {
	ClientID     string
	MemberID     uint64
	MemberHashID string
}

type UserEquipment struct {
	ZaClientID      string `json:"za_client_id"`
	Os              string `json:"os"`
	Idfa            string `json:"idfa"`
	IP              string `json:"ip"`
	Ua              string `json:"ua"`
	NetworkType     string `json:"network_type"`
	Caid            string `json:"caid"`
	Caid2           string `json:"caid2"`
	DeviceModel     string `json:"device_model"`
	OsRelease       string `json:"os_release"`
	ClientVersion   string `json:"client_version"`
	ClientCode      string `json:"client_code"`
	ScreenHeight    string `json:"screen_height"`
	ScreenWidth     string `json:"screen_width"`
	DeviceType      string `json:"device_type"`
	Manufacturer    string `json:"manufacturer"`
	NetworkOperator string `json:"network_operator"`
	CityCode        string `json:"city_code"`
	Oaid            string `json:"oaid"`
	AndroidID       string `json:"android_id"`
	Imei            string `json:"imei"`
}
