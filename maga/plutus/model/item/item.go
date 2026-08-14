package item

import (
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/addb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/androidappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/iosappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/shownumdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/skudb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
)

type Item struct {
	IndexAd                   *plutus_adindex_thrift.Ad
	IndexCreative             *plutus_adindex_thrift.CreativeInfo
	CreativeInfo              *creativedb.AdCreativeInfo
	ChannelPosPackageAdidCost float32
	ChannelPosAdidCost        float32
	CvrPcocStat               CvrPcocStat
	CtrPcocStat               CtrPcocStat

	DeliverID string
	Bottom    bool
	Common    bool
	ParentAd  *addb.Ad

	AndroidAppInfo *androidappdb.AndroidAppInfo
	IOSAppInfo     *iosappdb.IOSAppInfo

	EcpmScore          float64
	OriginECPM         float64
	Ctr                float64
	EstimateBid        float64
	Price              float64
	FactBidPrice       float64
	FactCtr            float64
	FactCvr            float64
	EstimateCpmBid     float64
	RankCVR            float64
	AlgFactors         map[string]string
	ModelCTR           float64
	ModelCVR           float64
	ModelLaunchScore   float64
	RankConvRate       float64
	ModelConvRate      float64
	ModelDCVR          float64
	RankDCVR           float64
	HasPredictorResult bool
	FreqEcpm           int64
	Suggestion         int64
	RelationScore      float64
	RelValueBidEcpm    float64
	PayScore           float64

	SimilarScore *float64

	VideoID       int64
	Render        *creativedb.LogoInfo
	Description   string
	VideoPrefetch *video_board_thrift.VideoDownloadMeta
	Video         *video_board_thrift.VideoMeta

	SkuObj          *skudb.SkuInfo
	ShowNumInfo     *shownumdb.ShowNum
	CurDateView     int
	CurDateClick    int
	HistoryAllClick int64

	RTABidCoefficient float64
	MobileCoefficient float64

	ChildCheck bool
	RankInfo   *RankCreativeInfo

	DeliverEcpmScore float64
	UserDeliverConf  *tokendb.UserDeliverConf
	DeliverIsCost    int64
	DeliverIsClick   int64
	DeliverImpCount  int64
	DeliverPrice     float64

	IsCarousel        bool
	CarouselItems     []*model.FrameItem
	CarouselID        string
	CarouselEcpmScore float64
	NotCarousel       bool

	Deliver DeliverData

	InteractionCopy string

	Shake              *ad_v2.Shake
	DynamicEffect      int32
	LaunchHotZoneStyle *int32
	LaunchButtonStyle  *ad_v2.UIClickButton
	LaunchButtons      []*ad_v2.ButtonInfo

	QuickPriceWeight      float64
	QuickPriceTraffic     int
	QuickPriceTrafficType string
	QuickPriceCTRExpGroup string
	QuickPriceNeedExplore bool
	CtrQuickDefaultType   string
	CvrQuickDefaultType   string
	OcpxAlphaWeight       float64
	OcpxDeepEcpm          float64
	OcpxShallowEcpm       float64

	BudgetFactor BudgetFactor

	ExternalCost float32

	ExternalAdvv float32

	Feature              *feature.ContentInfo
	ZhihuCreativeFeature *ad.CreativeInfo
	ZhihuContentFeature  *feature.ContentInfo

	BusinessSign    string
	CalibrationSign string

	Retention RetentionData

	RankFactor       RankFactors
	AnimateStyleType int

	NewInstallRetarget NewInstallRetargetData
	RewardCount        int64
}
