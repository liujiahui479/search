package promotion

import (
	"strconv"
	"strings"
)

const (
	PlacementOldCreative         = 0
	PlacementAllPlaceCreative    = 1
	PlacementSearchPlaceCreative = 2
)

type NewAsset struct {
	ID            int64  `json:"id"`
	BrandName     string `json:"brand_name"`
	BrandLogo     string `json:"brand_logo"`
	Title         string `json:"title"`
	Desc          string `json:"desc"`
	ImgSize       int64  `json:"img_size"`
	LandingUrl    string `json:"landing_url"`
	Cta           string `json:"cta"`
	ImgFullScreen bool   `json:"img_full_screen"`
}

type Creative struct {
	ID                    string `redis:"ct"`
	PID                   string `redis:"pt"`
	CreativeID            int64  `redis:"creative_id"`
	UID                   int64  `redis:"uid"`
	ContentGroupID        int64  `redis:"content_group_id"`
	Content               string `redis:"content"`
	ContentID             int64  `redis:"content_id"`
	AuthorID              int64  `redis:"author_member_id"`
	ContentType           string `redis:"content_type" handleby:"content_type"`
	Imps                  int64  `redis:"imps"`
	View                  int64  `redis:"view"`
	Pv                    int64  `redis:"pv"`
	HistoryCtr            float64
	HistoryEcpm           float64
	LandingURL            string   `redis:"landing_url"`
	ViewTracks            []string `redis:"imptrackers"`
	ClickTracks           []string `redis:"clicktrackers"`
	ValidTracks           []string `redis:"validtrackers"`
	ValidReadTracks       []string `redis:"validreadtrackers"`
	ActivityInfo          string   `redis:"activity_info"`
	ContentPluginRelation []string `redis:"content_plugin_relation"`
	CurrentDateCost       map[string]float64
	ZmStatus              int64 `redis:"zm_status"`
	SimHashID             int64 `redis:"sim_hash_id"`
	QuestionID            int64 `redis:"question_id"`
	ContentAttachUID      int64 `redis:"content_attach_uid"`
	// Deprecated: Use ContentAttachUID instead.
	ContentAttachUid            int64
	Title                       string `redis:"title"`
	Zk                          string
	ClusterID                   string                          `redis:"cluster_id"`
	ContentLandingURL           string                          `redis:"landing_url"`
	ParentID                    int64                           `redis:"parent_id"`
	BootState                   int64                           `redis:"boot_state"`
	TagoreSecondLevels          []int32                         `redis:"tagore_second_levels"`
	ContentPluginDomainRelation string                          `redis:"content_plugin_domain_relation"`
	ContentPluginType           int8                            `handleby:"content_plugin_domain_relation"`
	DynamicTitleInfos           []DynamicTitleInfo              `redis:"dynamic_titles"`
	OpenSearchDynamicTitle      int                             `redis:"open_search_dynamic_title"`
	SearchDynamicTitles         map[int64]SearchDynamicTitle    `redis:"search_dynamic_titles"`
	OpenFeedDynamicTitle        int                             `redis:"open_dynamic_title"`
	FeedDynamicTitles           map[int64]FeedDynamicTitle      `redis:"dynamic_titles"`
	IsVideoAnswer               bool                            `redis:"is_video_answer"`
	PluginHasCallback           int                             `redis:"plugin_has_callback"`
	CheckBudget                 int                             `redis:"check_budget"`
	IsBuySearchKeyword          int                             `redis:"is_buy_search_keyword"`
	IsGoods                     int                             `redis:"is_goods"`
	Placement                   int                             `redis:"placement"`
	SearchWordRecall            int                             `redis:"search_word_recall"`
	ContentAITitle              map[string]map[string][]AiTitle `redis:"content_ai_title"`
	CreativeAITitle             map[string]map[string][]AiTitle `redis:"creative_ai_title"`
	SearchCardTag               []string                        `redis:"search_card_tag"`
	AiTitleSwitch               int                             `redis:"ai_title_switch"`
	VirtualBusinessType         int                             `redis:"virtual_business_type"`
	SpuIDs                      []int64                         `redis:"spu_ids"`
	VideoResourceID             int64                           `redis:"video_resource_id"`
	VideoFlag                   int                             `redis:"video_flag"`
	DynamicTitleSwitch          int                             `redis:"dynamic_title_switch"`
	ContentPluginCategory       []string                        `redis:"content_plugin_category"`
	NewAsset                    NewAsset                        `redis:"new_asset"`
	AuthorAvatarPath            string                          `redis:"author_avatar_path"`
	AuthorFullName              string                          `redis:"author_full_name"`
}

const (
	VideoFlagNone int = iota
	VideoFlagAnswerwer
	VideoFlagPin
)

const (
	DynamicTitleUNK   = 0
	DynamicTitleOpen  = 1
	DynamicTitleClose = 2
)

const (
	PluginDomainWechat = 1
	PluginDomainBus    = 2
)

const (
	IsGoodsContent = 1
)

func (c *Creative) HasSearchDynamicTitle() bool {
	if c.OpenSearchDynamicTitle != DynamicTitleOpen {
		return false
	}

	for _, sdt := range c.SearchDynamicTitles {
		if !sdt.IsOriginTitle() {
			return true
		}
	}

	return false
}

func (c *Creative) HasFeedDynamicTitle() bool {
	if c.OpenFeedDynamicTitle != DynamicTitleOpen {
		return false
	}

	for _, dt := range c.FeedDynamicTitles {
		if dt.IsDynamicTitle() {
			return true
		}
	}

	return false
}

func (c *Creative) IsBuySearchKeywordCreative() bool {
	return c.IsBuySearchKeyword == 1
}

func (c *Creative) IsOpenIntelligentExpansion() bool {
	return c.SearchWordRecall == 0
}

func (c *Creative) IsWechatPluginDomain() bool {
	return c.ContentPluginType == PluginDomainWechat
}

func (c *Creative) IsBusPluginDomain() bool {
	return c.ContentPluginType == PluginDomainBus
}

func (c *Creative) IsGoodsContent() bool {
	return c.IsGoods == IsGoodsContent
}

func (c *Creative) GetContentType() string {
	length := 2
	contents := strings.Split(c.Content, ":")
	if len(contents) == length {
		return contents[0]
	}
	return ""
}

func (c *Creative) GetContentID() string {
	length := 2
	contents := strings.Split(c.Content, ":")
	if len(contents) == length {
		return contents[1]
	}
	return ""
}

func (c *Creative) GetCtID() string {
	length := 2
	contents := strings.Split(c.ID, ":")
	if len(contents) == length {
		return contents[1]
	}
	return ""
}

func (c *Creative) GetCPR() string {
	return strings.Join(c.ContentPluginRelation, ",")
}

func (c *Creative) IsSearchPlaceCreative() bool {
	return c.Placement == PlacementSearchPlaceCreative
}

func (c *Creative) GetSpuIDs() string {
	if c == nil || len(c.SpuIDs) == 0 {
		return ""
	}

	spuIDs := make([]string, 0, len(c.SpuIDs))
	for _, id := range c.SpuIDs {
		spuIDs = append(spuIDs, strconv.FormatInt(id, 10))
	}
	return strings.Join(spuIDs, ",")
}

type AiTitle struct {
	TitleID int64  `json:"titleId,omitempty"`
	Title   string `json:"title,omitempty"`
}

type AlgoAiTitle struct {
	Title       string `json:"title,omitempty"`
	TitleSource int8   `json:"TitleSource,omitempty"`
}

type SearchDynamicTitle struct {
	TitleID       int64     `json:"title_id"`
	Title         string    `json:"title"`
	ContentID     int64     `json:"content_id"`
	ContentType   int       `json:"content_type"`
	IsDynamic     int       `json:"is_dynamic"`
	BertEmbedding []float64 `json:"-"`
	SegmentResult []byte    `json:"-"`
	PluginCTR     float64   `json:"-"`
	TitleSource   int8      `json:"title_source"`
}

func (t *SearchDynamicTitle) IsOriginTitle() bool {
	return t.IsDynamic == 0
}

type DynamicTitleInfo struct {
	DynamicID   int64  `thrift:"dynamic_id,1,required" db:"dynamic_id" json:"dynamic_id"`
	ContentType int64  `thrift:"content_type,2,required" db:"content_type" json:"content_type"`
	ContentID   int64  `thrift:"content_id,3,required" db:"content_id" json:"content_id"`
	Title       string `thrift:"title,4,required" db:"title" json:"title"`
	Desc        string `thrift:"desc,5,required" db:"desc" json:"desc"`
	CreativeID  int64  `thrift:"creative_id,6,required" db:"creative_id" json:"creative_id"`
}

type FeedDynamicTitle struct {
	TitleID     int64   `json:"title_id"`
	Title       string  `json:"title"`
	Desc        string  `json:"desc"`
	IsDynamic   int     `json:"is_dynamic"`
	Score       float64 `json:"-"`
	TitleSource int8    `json:"title_source"`
	GenType     int8    `json:"-"`
	Word        string  `json:"-"`
}

func (t *FeedDynamicTitle) IsDynamicTitle() bool {
	return t.IsDynamic == 1
}
