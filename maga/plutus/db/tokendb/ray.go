package tokendb

import (
	"context"
	"time"

	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

//nolint:gosec
const (
	TokenVideoComponent          = "video_component"
	TokenVideoComponentCampaign  = "video_component_campaign"
	TokenXiaomiDeeplink          = "deeplink_xiaomi_switch"
	TokenAmAdVideoExp            = "am_ad_video2_exp"
	TokenDeepLinkJumpTime        = "deep_link_jump_time"
	TokenNoDigitalUnionIDFA      = "no_digital_union_idfa"
	TokenSupportECPM             = "support_ecpm_cost"
	TokenLaunchUp                = "launch_dp"
	TokenViewAsClick             = "view_as_click"
	TokenContentTargetedEffectAd = "content_targeted_effect_ad"
	TokenMaxPercent5209          = "5209_maxpercent"
	TokenMaxDeliver              = "max_deliver"
	Token777BlackContent         = "777_black"
	Token777Topic                = "777_topic"
	TokenView5311                = "view_5311"
	TokenNotPlayClick            = "not_play_click"
	TokenECPMLimit               = "ecpm_limit"
	TokenHourClick               = "hour_click"
	TokenAppList                 = "app_list"
	TokenQuickPredictor          = "quick_predictor"
	TokenDreamPredictor          = "dream_predictor"
	TokenQuickPredictorPosition  = "quick_predictor_position"
	TokenQuickAutoPriceExplorers = "quick_auto_price_explorers"
	TokenSSPDeliver              = "ssp_deliver"
	TokenChannelTesting          = "channel_testing"
	TokenSupport                 = "support"
	TokenNo5311Freq              = "no_5311_freq"
	TokenMobileRTA               = "mobile_rta"
	TokenNotConvFilter           = "not_conv_filter"
	TokenNotBidFloor             = "not_bid_floor"
	TokenPosEcpm                 = "pos_ecpm_fen"
	TokenEffectDMPCrowd          = "effect_dmp_crowd"
	TokenNotPCTCVR               = "not_pctcvr"
)

const (
	TokenTypeProduct     = "product_id"
	TokenTypeProductUID  = "product_uid"
	TokenTypeProductUUID = "product_uuid"
	TokenTypeUserID      = "advertiser_id"
	TokenTypeCampaignID  = "campaign_id"
	TokenTypeAdIDType    = "ad_id"
	TokenTypeCreative    = "creative_id"
	TokenTypeIndustryID  = "industry_id"
	TokenTypeContent     = "content"
	TokenTypeAll         = "all"
	TokenTypePackageName = "package_name"
	TokenTypeThirdZoneID = "third_zone_id"
	TokenTypeChannel     = "channel_id"
)

type SupportStrategy struct {
	Weight    float64   `json:"weight_factor"`
	Cost      float64   `json:"cost_factor"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Zone      []int64   `json:"zone_ids"`
	Start     time.Time `json:"-"`
	End       time.Time `json:"-"`
}

type PlutusToken struct {
	TokenType   string `db:"type"`
	TargetID    int64  `db:"target_id"`
	TargetValue string `db:"target_value"`
	Token       string `db:"token"`
	Expand      string `db:"expand"`

	UserCity                  []int64            `db:"-"`
	SupportStrategy           *SupportStrategy   `db:"-"`
	ContentTarget             *ContentTarget     `db:"-"`
	Slide                     *Slide             `db:"-"`
	FloatCornerBlackContentID map[string][]int64 `db:"-"`
	FloatCornerTopicIDs       []int64            `db:"-"`
}

type CrowdMode string

const (
	CrowdModeInclude CrowdMode = "include"
	CrowdModeExclude CrowdMode = "exclude"
)

type CrowdRule struct {
	Mode     CrowdMode `json:"mode"`
	CrowdIDs []int64   `json:"crowd_ids"`
}

type Slide struct {
	SlideTimeOne int64
	SlideTimeTwo int64
	SlideEnd     bool
}

type PlutusTokenKey struct {
	TokenType   string
	TargetID    int64
	TargetValue string
	Token       string
}

type QuickPredictor struct {
	PackageName string  `json:"package_name"`
	Channel     int64   `json:"channel"`
	PosID       string  `json:"pos_id"`
	ModelCtr    float64 `json:"model_ctr"`
	ModelCvr    float64 `json:"model_cvr"`
}

type QuickAutoPriceExplorerConf struct {
	ExpType   string             `json:"exp_type"`
	ExpGroups map[string]float64 `json:"exp_groups"`
}
type UserDeliverConf struct {
	ID                    int64               `json:"id"`
	TargetCTR             int                 `json:"target_ctr"`
	Permillage            int                 `json:"permillage"`
	ViewIntervalHour      int                 `json:"view_interval_hour"`
	UUIDClickIntervalHour int                 `json:"uuid_interval_hour"`
	Conv                  string              `json:"conv"`
	ConvPrice             int                 `json:"conv_price"`
	Close5311             int                 `json:"close_5311"`
	Close5209             int                 `json:"close_5209"`
	Close5208             int                 `json:"close_5208"`
	MinCVR                float64             `json:"min_cvr"`
	ChannelPackage        map[string][]string `json:"channel_package"`
	AppList5311           int                 `json:"app_list_5311"`
	AppList5209           int                 `json:"app_list_5209"`
	AppList5208           int                 `json:"app_list_5208"`
	PCTCVR                float64             `json:"pctcvr"`
	TargetCPM             float64             `json:"target_cpm"`
	MaxCostThreshold      float64             `json:"max_cost_threshold"`
	IncAppList5208        []string            `json:"inc_app_list_5208"`
	ExcAppList5208        []string            `json:"exc_app_list_5208"`
	IncAppList5209        []string            `json:"inc_app_list_5209"`
	ExcAppList5209        []string            `json:"exc_app_list_5209"`
	IncAppList5311        []string            `json:"inc_app_list_5311"`
	ExcAppList5311        []string            `json:"exc_app_list_5311"`
	AttrHourClickLimit    int64               `json:"attr_hour_click_limit"`
	IsOpenSmoothAttr      int                 `json:"is_open_smooth_attr"`
	ADSmooth              int                 `json:"ad_smooth"`
	MaxPreCost            float64             `json:"max_pre_cost"`
}

type ContentTarget struct {
	CreativeID []int64   `json:"creative_id"`
	StartTime  string    `json:"start_time"`
	EndTime    string    `json:"end_time"`
	Start      time.Time `json:"-"`
	End        time.Time `json:"-"`
}

type ViewAsClick struct {
	Percent  int64   `json:"percent"`
	ModelCVR float64 `json:"model_cvr"`
}

type ChannelTestConfig struct {
	ID      int64
	Channel []int64 `json:"channel"`
}

type Support struct {
	ECPM      float64   `json:"weight_factor"`
	Cost      float64   `json:"cost_factor"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Start     time.Time `json:"-"`
	End       time.Time `json:"-"`
}

type No5311Freq struct {
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Start     time.Time `json:"-"`
	End       time.Time `json:"-"`
}

func GetNoDigitalUnionIDFA(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context, advertiserID int64) (*PlutusToken, error) {
	return tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenNoDigitalUnionIDFA,
		TokenType: TokenTypeUserID,
		TargetID:  advertiserID,
	})
}

func GetVideoComponent(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context, creativeID int64) (*PlutusToken, error) {
	return tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenVideoComponent,
		TokenType: TokenTypeCreative,
		TargetID:  creativeID,
	})
}

func GetVideoComponentAll(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context) (*PlutusToken, error) {
	return tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenVideoComponent,
		TokenType: TokenTypeAll,
		TargetID:  0,
	})
}

func GetXiaomiDeeplink(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context, advertiserID int64) (*PlutusToken, error) {
	return tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenXiaomiDeeplink,
		TokenType: TokenTypeUserID,
		TargetID:  advertiserID,
	})
}

func GetAmAdVideoExp(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context, creativeID int64) (*PlutusToken, error) {
	return tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenAmAdVideoExp,
		TokenType: TokenTypeCreative,
		TargetID:  creativeID,
	})
}

func GetDeepLinkJumpTimeAll(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context) int64 {
	token, _ := tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenDeepLinkJumpTime,
		TokenType: TokenTypeAll,
		TargetID:  0,
	})
	if token != nil && token.Expand != "" {
		return cast.ToInt64(token.Expand)
	}
	return 0
}

func GetLaunchUp(tokenKV db.KV[PlutusTokenKey, *PlutusToken], ctx context.Context, creativeID int64) string {
	token, _ := tokenKV.Get(ctx, PlutusTokenKey{
		Token:     TokenLaunchUp,
		TokenType: TokenTypeCreative,
		TargetID:  creativeID,
	})
	if token != nil {
		return token.Expand
	}
	return ""
}

func GetFloatCornerTopicID(ctx context.Context, tokenKV db.KV[PlutusTokenKey, *PlutusToken], uid int64) ([]int64, bool) {
	token, _ := tokenKV.Get(ctx, PlutusTokenKey{
		Token:     Token777Topic,
		TokenType: TokenTypeUserID,
		TargetID:  uid,
	})

	if token == nil {
		return nil, false
	}
	return token.FloatCornerTopicIDs, true
}

func FloatCornerBlackContentID(ctx context.Context, tokenKV db.KV[PlutusTokenKey, *PlutusToken], uid, contentID int64, contentType string) bool {
	token, _ := tokenKV.Get(ctx, PlutusTokenKey{
		Token:     Token777BlackContent,
		TokenType: TokenTypeUserID,
		TargetID:  uid,
	})

	if token == nil {
		return true
	}
	tokens := token.FloatCornerBlackContentID[contentType]
	if len(tokens) == 0 {
		return true
	}

	for _, t := range tokens {
		if t == contentID {
			return false
		}
	}
	return true
}
