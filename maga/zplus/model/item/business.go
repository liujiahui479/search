package item

import (
	"encoding/json"

	zplusModel "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/thrift-go/content_deliver_index_thrift/ad_keyword_match"
)

type BusinessData struct {
	SessionID         string `json:"session_id"`
	Sign              string
	MatchCrowds       []string `json:"match_crowds"`
	TrackURLQueryInfo *zplusModel.TrackURLQueryInfo
	DeliverLogInfo    zplusModel.DeliverLogInfo

	HasCardShow             bool         `json:"has_card_show"`
	HasPageShow             bool         `json:"has_page_show"`
	ZPlusProductType        int          `json:"ZPlusProductType"`
	IsSecondCostUser        bool         `json:"isSecondCostUse"`
	EcpcTag                 int64        `json:"ecpc_tag"`
	IsGoodsZhiPlus          bool         `json:"is_goods_zhiplus"`
	IsWalletColdStart       bool         `json:"is_wallet_cold_start"`
	IsAlgColdStart          bool         `json:"is_alg_cold_start"`
	IsColdStartDeliverItem  bool         `json:"is_cold_start_deliver_item"`
	CustomBoostStrategy     *CustomBoost `json:"custom_boost_strategy"`
	BreackTimeFilter        int          `json:"break_time_filter"`
	IntelligentTargetDetail string       `json:"intelligent_target_detail"`
	ContentPluginRelation   string       `json:"content_plugin_relation"`
	CrowdPackID             string       `json:"crowd_pack_id"`
	DeliverTopicList        string       `json:"deliver_topic_list"`
	NegFeedback             float64      `json:"negFeedback"`
	IsBlockedAuthor         bool         `json:"is_blocked_author"`

	OptimalStyle           *OptimalStyle
	AlgNeedStyle           *AlgNeedStyle
	ImageStyle             int64
	IsPlantTree            bool
	IsNative               bool
	Level                  promotion_deliver.SearchLevel
	SearchMatchKeyword     *ad_keyword_match.CreativeSearchKeywordPrice
	RenderedFields         *RenderedFields
	MatchedWildcardTitle   *promotion.MatchedWildcardTitle `json:"matched_wildcard_title"`
	AidynamicTitleMergeMap map[string]promotion.AiTitle
	AiTitleString          string
	AiTitleSource          int8
}

type CustomBoost struct {
	multiplier  float64
	upper       float64
	customCtr   float64
	customCvr   float64
	industryCtr float64
	industryCvr float64
}

type RenderedFields struct {
	Ctr float64
}

type OptimalStyle struct {
	ImageStyle    *ImageStyle
	TagStyleToken string
}

type ImageStyle struct {
	Mode content.ImageShowMode
	List []*promotion_deliver.ImageInfo
}

type AlgNeedStyle struct {
	Image string `json:"image"`
	Tag   string `json:"tag"`
	Style string `json:"style"`
}

func (a *AlgNeedStyle) String() string {
	b, _ := json.Marshal(a)
	return string(b)
}
