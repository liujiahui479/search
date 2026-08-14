package context

import (
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Context struct {
	SearchQuery   string
	SearchWords   []string
	QueryBertD64  []float64
	QueryBertD128 []float64
	TopicID       int64
	MediaType     []int64

	ContextAnswerID    int64
	ContextArticleID   int64
	ContextQuestionID  int64
	ContentIsEducation bool
	ContentIsPaid      bool

	StartType string
	IsNewUser bool

	ZmSessionID       string
	ZmAge             int64
	ZmCityCode        int64
	ZMCrowdPackageIDs []string
	ZMImageRatio      []string

	OperatorType       string
	DeviceID           string
	DeviceIDType       int64
	GameTags           []string
	PackageTags        []string
	Package7dTags      []string
	PackageRatio       []float64
	FirstIndustryTags  []string
	SecondIndustryTags []string
	OppoGender         string
	OppoAgeBucket      string

	PageIndex string

	Latitude     float64
	Longitude    float64
	Location     string
	HomePageType string `gen:"truGetNetWorke" useMap:"true"`
	FullSize     string
	NonFullSize  string

	ContentLength int64
	AdCount       int

	XAdStyles      map[string]string
	XAbParam       string
	AdIndexAdjust  string
	CoordLat       string
	CoordLng       string
	AdNativeType   string
	UtmSource      string
	StressTest     string
	LinkageExpInfo map[string]string
	CanvasVersion  string

	CpcBidFloor        float64
	CpmBidFloor        float64
	MatchSampling      bool
	SupportTemplateID  []int64
	RTAFreq            *RTAFrequency
	OCPMSecondBidFloor float64
	OCPCSecondBidFloor float64
	AdvertiserBlack    []int64
	ProductIDBlack     map[int64]struct{}
	ProductUIDBlack    map[int64]struct{}
	IndustryBlack      map[int64]struct{}
	SupportTargetType  map[string]struct{}

	CPMThreshold                 float64
	ProductClose                 map[int64]int64
	CreativeClick                map[int64]int64
	CreativeClose                map[int64]int64
	DisinclineProductClose       map[int64]struct{}
	Irrelevant                   *NegativeIrrelevant
	NegativeFeedbackProductClose map[int64]int64
	ContextTopic                 *[]int64
	AdVideo                      string

	ContentEmbedding  []float32
	ContentCreativeID []int64

	FrequencyType int64

	ProductUIDDeliverX        map[int64][]int64
	CreativeIDDeliverX        map[int64][]int64
	PackageProductUIDDeliverX map[int64][]int64

	RewardProductUUIDConversionDownload map[int64][]int64
	RewardProductUUIDConversionTuneup   map[int64][]int64

	ProductUUIDClick map[int64]int64
	AdvertiserClick  map[int64]int64

	NotRtaCampaigns map[int64]struct{}
	NotBidCampaigns map[int64]struct{}
	StrategySkus    map[int64]string
	StrategyBids    map[int64]float64

	IsNewAderBoost  int32
	RtaTokenItems   map[string]*TokenItem
	RtaTokenResults map[string]*RtaResult

	NoAd string

	BiddingList          []*model.FrameItem
	CreativeFreqNextTime int64
	CanvasVersion542     int64

	RetItems []*model.FrameItem

	Deliver         DeliverData
	HourClick       map[int64]int64
	HourAttrClick   map[int64]int64
	SecondAttrClick map[int64]int64
	ConvList        map[int64][]int64

	EcpmThresholdLevel int
	ChannelType        int

	ThirdZoneIDBundleIDDayClick        int64
	ThirdZoneIDBundleIDDayPctrSum      float32
	ThirdZoneIDBundleIDDayModelPctrSum float32
	WholeDayClick                      int64
	WholeDayPctrSum                    float32

	ThirdZoneIDBundleIDHourClick        int64
	ThirdZoneIDBundleIDHourPctrSum      float32
	ThirdZoneIDBundleIDHourModelPctrSum float32
	CtrPcocCalibationExpID              string
	CvrPcocCalibationExpID              string
	ModelLaunchExpID                    string

	Feature               *feature.ContextInfo
	ZhihuFeature          *feature.ContextInfo
	IsMaxAnimateStyleFreq bool
	ExpAnimateStyleType   int

	RankMark               bool
	RetentionData          RetentionData
	MobileData             MobileData
	NewInstallRetargetData NewInstallRetarget

	PredictorResponse any
}

const (
	EcpmThresholdLevelNone = iota
	EcpmThresholdLevelHighValue
)

const (
	ChannelTypeNone      int = 0
	ChannelTypeWhitelist int = 1
	ChannelTypeProbe     int = 2
)
