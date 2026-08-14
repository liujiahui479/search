package msgmodel

import (
	"fmt"
	"slices"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"github.com/duke-git/lancet/v2/slice"
)

var busPDomains = []string{"taobao.com", "jd.com", "yangkeduo.com", "pinduoduo.com", "smallfighter.com"}

const wechatPDomain = "qq.com"

type CreativeMsg struct {
	MsgID                       int64  `json:"msg_id"`
	MsgVersion                  int64  `json:"msg_version"`
	MsgTime                     int64  `json:"msg_time"`
	CreativeID                  int64  `json:"creative_id"`
	AdID                        int64  `json:"ad_id"`
	EntityID                    int64  `json:"entity_id"`
	CampaignID                  int64  `json:"campaign_id"`
	UserID                      int64  `json:"user_id"`
	UID                         int64  `json:"uid"`
	FcBy                        int64  `json:"fc_by"`
	CreativeCreateTime          int64  `json:"creative_create_time"`
	ContentGroupID              int64  `json:"content_group_id"`
	MsgType                     string `json:"msg_type"`
	LandingURL                  string `json:"landing_url"`
	TargetType                  string `json:"target_type"`
	Asset                       string `json:"asset"`
	NewAsset                    string `json:"new_asset"`
	ZoneStyle                   string `json:"zone_style"`
	NewZoneStyle                string `json:"new_zone_style"`
	AuthorAvatarPath            string `json:"author_avatar_path"`
	AuthorFullName              string `json:"author_full_name"`
	AuthorMemberID              int64  `json:"author_member_id"`
	ImpTrackers                 string `json:"imptrackers"`
	ClickTrackers               string `json:"clicktrackers"`
	ActivityInfo                string `json:"activity_info"`
	ContentPluginRelation       string `json:"content_plugin_relation"`
	ZmStatus                    int64  `json:"zm_status"`
	ValidTrackers               string `json:"validtrackers"`
	ValidReadTrackers           string `json:"validreadtrackers"`
	ContentAttachUID            int64  `json:"content_attach_uid"`
	ParentID                    int64  `json:"parent_id"`
	BootState                   int    `json:"boot_state"`
	ContentPluginDomainRelation string `json:"content_plugin_domain_relation"`
	OpenSearchDynamicTitle      int    `json:"open_search_dynamic_title"`
	SearchDynamicTitles         string `json:"search_dynamic_titles"`
	OpenDynamicTitle            int    `json:"open_dynamic_title"`
	DynamicTitles               string `json:"dynamic_titles"`
	IsVideoAnswer               bool   `json:"is_video_answer"`
	PluginHasCallback           int    `json:"plugin_has_callback"`
	Title                       string
	BootInfo                    string   `json:"boot_info"`
	CheckBudget                 int      `json:"check_budget"`
	SearchKeywords              string   `json:"search_keywords"`
	IsGoods                     int      `json:"is_goods"`
	Placement                   int      `json:"placement"`
	SearchWordRecall            int      `json:"search_word_recall"`
	SearchMaskKeywords          string   `json:"search_mask_keywords"`
	VirtualBusinessType         int      `json:"virtual_business_type"`
	WildcardTitles              string   `json:"wildcard_titles"`
	SpuIDs                      string   `json:"spu_ids"`
	VideoResourceID             int64    `json:"video_resource_id"`
	VideoFlag                   int      `json:"video_flag"`
	QuestionID                  int64    `json:"question_id"`
	ContentAITitle              string   `json:"content_ai_title"`
	CreativeAITitle             string   `json:"creative_ai_title"`
	CardTag                     string   `json:"card_tag"`
	AiTitleSwitch               int      `json:"ai_title_switch"`
	DynamicTitleSwitch          int      `json:"dynamic_title_switch"`
	ContentPluginCategory       []string `json:"content_plugin_category"`
}

type NewAssert struct {
	Title string `json:"title"`
}

type XgCreativeBootInfoMsg struct {
	BootState     int64 `json:"boot_state"`
	BootID        int64 `json:"boot_id"`
	BootBudget    int64 `json:"boot_budget"`
	BootTime      int64 `json:"boot_time"`
	BootStartTime int64 `json:"boot_start_time"`
}

func (c *CreativeMsg) GetTitle() (string, error) {
	if len(c.Title) != 0 {
		return c.Title, nil
	}

	asset := &NewAssert{}
	err := json.Unmarshal([]byte(c.NewAsset), asset)
	if err != nil {
		return "", err
	}
	return asset.Title, nil
}

func (c *CreativeMsg) GetContentType() PromotionContentType {
	switch {
	case strings.Contains(c.LandingURL, "answer"):
		return PromotioncontenttypeAnswer
	case strings.Contains(c.LandingURL, "zhuanlan"):
		return PromotioncontenttypeArticle
	case strings.Contains(c.LandingURL, "zvideo"):
		return PromotioncontenttypeZvideo
	case strings.Contains(c.LandingURL, "pin"):
		return PromotioncontenttypePin
	default:
		return 0
	}
}

func (c *CreativeMsg) GetContentTypeString() string {
	contentType := c.GetContentType()

	switch contentType {
	case PromotioncontenttypeAnswer:
		return AnswerType
	case PromotioncontenttypeArticle:
		return PostType
	case PromotioncontenttypeZvideo:
		return ZVideoType
	case PromotioncontenttypePin:
		return PinType
	default:
		return ""
	}
}

func (c *CreativeMsg) GetContent() string {
	contentType := c.GetContentType()
	contentID := c.EntityID

	var token string
	switch contentType {
	case PromotioncontenttypeAnswer:
		token = fmt.Sprintf(PrefixAnswerKey, contentID)
	case PromotioncontenttypeArticle:
		token = fmt.Sprintf(PrefixArticleKey, contentID)
	case PromotioncontenttypeZvideo:
		token = fmt.Sprintf(PrefixVideoKey, contentID)
	case PromotioncontenttypePin:
		token = fmt.Sprintf(PrefixPinKey, contentID)
	default:
		token = ""
	}
	return token
}

func (c *CreativeMsg) GetUniqueID() model.FrameUniqueID {
	contentType := c.GetContentType()
	contentID := c.EntityID

	var typ model.FrameDocType
	switch contentType {
	case PromotioncontenttypeAnswer:
		typ = model.FrameDocTypeAnswer
	case PromotioncontenttypeArticle:
		typ = model.FrameDocTypeArticle
	case PromotioncontenttypeZvideo:
		typ = model.FrameDocTypeZVideo
	case PromotioncontenttypePin:
		typ = model.FrameDocTypePin
	default:
		typ = model.FrameDocTypeUnknown
	}

	return model.FrameUniqueID{
		DocType: typ,
		Id:      contentID,
	}
}

func (c *CreativeMsg) IsBuySearchKeyword() int {
	var buybSearchKeyword int
	if c.SearchKeywords != "" && c.SearchKeywords != "[]" {
		buybSearchKeyword = 1
	}
	return buybSearchKeyword
}

func (c *CreativeMsg) GetBootInfo() (*XgCreativeBootInfoMsg, error) {
	bi := &XgCreativeBootInfoMsg{BootState: BootInfoStateClose, BootID: BootID}
	err := json.Unmarshal([]byte(c.BootInfo), bi)
	if err != nil {
		return bi, err
	}
	return bi, nil
}

func (c *CreativeMsg) GetContentPluginType() int8 {
	var pluginType int8
	domains := strings.Split(c.ContentPluginDomainRelation, ",")
	if slices.Contains(domains, wechatPDomain) {
		pluginType = promotion.PluginDomainWechat
	} else if insDomains := slice.Intersection(domains, busPDomains); len(insDomains) > 0 {
		pluginType = promotion.PluginDomainBus
	}

	return pluginType
}
