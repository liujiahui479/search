package addb

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type Ad struct {
	AdID                 int64   `json:"ad_id"`
	Status               int32   `json:"status"`
	CampaignID           int64   `json:"campaign_id"`
	UserID               int64   `json:"user_id"`
	AdName               string  `json:"ad_name"`
	TemplateName         string  `json:"template_name"`
	DateBegin            string  `json:"date_begin"`
	DateEnd              string  `json:"date_end"`
	ZoneIDs              string  `json:"zone_ids"`
	Targeting            string  `json:"targeting"`
	BidType              int64   `json:"bid_type"`
	Price                float64 `json:"price"`
	ProductID            int64   `json:"product_id"`
	ProductUID           int64   `json:"product_uid"`
	IndustryID           int64   `json:"industry_id"`
	Strategy             int64   `json:"strategy"`
	CampaignServingLevel string  `json:"campaign_serving_level"`
	UserServingLevel     string  `json:"user_serving_level"`
	Probability          int64   `json:"probability"`
	CreativeTargeting    string  `json:"creative_targeting"`
	MsgVersion           int64   `json:"msg_version" gorm:"column:version"`
	MsgID                int64   `json:"msg_id"`
	MsgType              string  `json:"msg_type"`
	TargetType           string  `json:"target_type"`
	TemplateID           int64   `json:"template_id"`
	ParentID             int64   `json:"parent_id"`
	DownloadSilent       int64   `json:"silence_download" gorm:"column:silence_download"`
	OfficeOnly           int64   `json:"office_only"`
	ApkName              string  `json:"apk_name"`
	BundleID             string  `json:"bundle_id"`
	OcpcStatus           int64   `json:"ocpc_status"`
	ConversionPrice      int64   `json:"conversion_price"`
	NewTemplateID        int64   `json:"new_template_id"`
	NewTemplateName      string  `json:"new_template_name"`
	CampaignDailyBudget  int64   `json:"campaign_daily_budget"`
	MsgTime              int64   `json:"msg_time"`
	AdUpdateTime         int64   `json:"ad_update_time"`
	OcpxSecondStart      int64   `json:"ocpx_second_start"`
	OcpxGoal             int64   `json:"ocpx_goal"`
	PutSpeed             int64   `json:"put_speed"`
	PositionIDs          string  `json:"position_ids"`
	SearchWords          string  `json:"search_word"`
	BidCoefficient       string  `json:"bid_coefficient"`
	UserSupportStage     int64   `json:"user_support_stage"`
	IsSmartTargeting     int64   `json:"is_smart_targeting"`
	UserSupportStartDate int64   `json:"user_support_start_date"`
	ExperimentCount      int64   `json:"experiment_count"`
	AgentID              int64   `json:"agent_id"`
	IntelligentConvLevel int64   `json:"intelligent_conv_level"`
	DPA                  string  `json:"dpa_info"`
	TrafficSource        int64   `json:"traffic_source"`
	ProductName          string  `json:"product_name"`
	ProductUUID          int64   `json:"product_uuid"`

	TargetInfo               Target                 `gorm:"-"`
	Creatives                []*AdCreative          `gorm:"-"`
	SearchWordMap            map[string]*SearchWord `gorm:"-"`
	SearchBidCoefficientInfo SearchBidCoefficient   `gorm:"-"`
	CampaignServingLevelMap  map[string]int64       `gorm:"-"`
	UserServingLevelMap      map[string]int64       `gorm:"-"`
	Zone                     []int64                `gorm:"-"`
	PositionID               []int64                `gorm:"-"`
	KeywordsMap              map[string]string      `gorm:"-"`
	InterestMap              map[int64]struct{}     `gorm:"-"`
	AppMap                   map[string]struct{}    `gorm:"-"`
	AppCategoryMap           map[int64]struct{}     `gorm:"-"`
	DPAInfo                  DPAInfo                `gorm:"-"`
	IsParseValid             bool                   `gorm:"-"`
}

func (ad *Ad) Parse(ctx context.Context) bool {
	return ad.parseSearch(ctx) &&
		ad.parseServingLevel(ctx) &&
		ad.parseZone(ctx) &&
		ad.parsePositionID(ctx) &&
		ad.parseTarget(ctx) &&
		ad.parseDPA(ctx) &&
		ad.parseCreativeTargeting(ctx)
}

func (ad *Ad) parseSearch(ctx context.Context) bool {
	return ad.parseSearchWord(ctx) && ad.parseSearchBidCoefficientInfo(ctx)
}

func (ad *Ad) parseSearchWord(ctx context.Context) bool {
	if len(ad.SearchWords) == 0 {
		return true
	}

	var sws []*SearchWord
	if e := json.Unmarshal([]byte(ad.SearchWords), &sws); e != nil {
		log.Errorf(ctx, "ad: parse[%d]SearchWords[%s]", ad.AdID, e.Error())
		return false
	}
	if len(sws) == 0 {
		return true
	}

	ad.SearchWordMap = make(map[string]*SearchWord, len(sws))
	for _, sw := range sws {
		ad.SearchWordMap[sw.Word] = sw
	}
	return true
}

func (ad *Ad) parseSearchBidCoefficientInfo(ctx context.Context) bool {
	if len(ad.BidCoefficient) == 0 {
		return true
	}

	if e := json.Unmarshal([]byte(ad.BidCoefficient), &ad.SearchBidCoefficientInfo); e != nil {
		log.Errorf(ctx, "ad: parse[%d]BidCoefficient[%s]", ad.AdID, e.Error())
		return false
	}
	return true
}

func (ad *Ad) parseServingLevel(ctx context.Context) bool {
	if e := json.Unmarshal([]byte(ad.CampaignServingLevel), &ad.CampaignServingLevelMap); e != nil {
		log.Errorf(ctx, "ad: parse adID[%d]CampaignServingLevel[%s]Err[%s]", ad.AdID, ad.CampaignServingLevel, e.Error())
		return false
	}
	if e := json.Unmarshal([]byte(ad.UserServingLevel), &ad.UserServingLevelMap); e != nil {
		log.Errorf(ctx, "ad: parse adID[%d]UserServingLevel[%s]Err[%s]", ad.AdID, ad.UserServingLevel, e.Error())
		return false
	}
	return true
}

func (ad *Ad) parseZone(ctx context.Context) bool {
	if e := json.Unmarshal([]byte(ad.ZoneIDs), &ad.Zone); e != nil {
		log.Errorf(ctx, "ad: parse adID[%d]ZoneIDs[%s]Err[%s]", ad.AdID, ad.ZoneIDs, e.Error())
		return false
	}
	return true
}

func (ad *Ad) parsePositionID(ctx context.Context) bool {
	if e := json.Unmarshal([]byte(ad.PositionIDs), &ad.PositionID); e != nil {
		log.Errorf(ctx, "ad: parse adID[%d]PositionIDs[%s]Err[%s]", ad.AdID, ad.PositionIDs, e.Error())
		return false
	}
	return true
}

func (ad *Ad) parseTarget(ctx context.Context) bool {
	if e := json.Unmarshal([]byte(ad.Targeting), &ad.TargetInfo); e != nil {
		log.Errorf(ctx, "ad: parse AdID[%d]Targeting[%s]Err[%s]", ad.AdID, ad.Targeting, e.Error())
		return false
	}
	ad.parseTargetKeyword()
	ad.parseTargetInterest()
	ad.parseTargetAPP()
	ad.parseTargetAPPCategory()
	return true
}

func (ad *Ad) parseTargetKeyword() {
	if len(ad.TargetInfo.Keyword) == 0 {
		return
	}
	ad.KeywordsMap = make(map[string]string, len(ad.TargetInfo.Keyword))
	for _, kw := range ad.TargetInfo.Keyword {
		ad.KeywordsMap[kw] = kw
	}
}

func (ad *Ad) parseTargetInterest() {
	if len(ad.TargetInfo.Interest) == 0 {
		return
	}
	ad.InterestMap = make(map[int64]struct{}, len(ad.TargetInfo.Interest))
	for _, it := range ad.TargetInfo.Interest {
		ad.InterestMap[it] = struct{}{}
	}
}

func (ad *Ad) parseTargetAPP() {
	if len(ad.TargetInfo.AppInclude)+len(ad.TargetInfo.AppInclusion) == 0 {
		return
	}
	ad.AppMap = make(map[string]struct{}, len(ad.TargetInfo.AppInclude)+len(ad.TargetInfo.AppInclusion))
	for _, app := range ad.TargetInfo.AppInclude {
		ad.AppMap[app] = struct{}{}
	}
	for _, app := range ad.TargetInfo.AppInclusion {
		ad.AppMap[app] = struct{}{}
	}
}

func (ad *Ad) parseTargetAPPCategory() {
	if len(ad.TargetInfo.AppCategory) == 0 {
		return
	}
	ad.AppCategoryMap = make(map[int64]struct{}, len(ad.TargetInfo.AppCategory))
	for _, ct := range ad.TargetInfo.AppCategory {
		ad.AppCategoryMap[ct] = struct{}{}
	}
}

func (ad *Ad) parseDPA(ctx context.Context) bool {
	if ad.DPA == "" {
		return true
	}
	if e := json.Unmarshal([]byte(ad.DPA), &ad.DPAInfo); e != nil {
		log.Errorf(ctx, "ad: parse[%d]DPAInfo[%s]", ad.AdID, e.Error())
		return false
	}
	return true
}

func (ad *Ad) parseCreativeTargeting(ctx context.Context) bool {
	if ad.CreativeTargeting == "" {
		return true
	}
	if e := json.Unmarshal([]byte(ad.CreativeTargeting), &ad.Creatives); e != nil {
		log.Errorf(ctx, "ad: parse[%d]CreativeTargeting[%s]", ad.AdID, e.Error())
		return false
	}
	return true
}

type Target struct {
	Os                 []int64           `json:"os"`
	Network            []int64           `json:"network"`
	Gender             []int64           `json:"gender"`
	AgeScope           []int64           `json:"age"`
	Keyword            []string          `json:"keyword"`
	EquipmentPrice     []int64           `json:"equipmentPrice"`
	AppCategory        []int64           `json:"appCategory"`
	AppCategoryExclude []int64           `json:"excludeAppCategory"`
	AppInclude         []string          `json:"appInclude"`
	AppExclude         []string          `json:"appExclude"`
	AppInclusion       []string          `json:"appInclusion"`
	AppExclusion       []string          `json:"appExclusion"`
	Time               map[int64][]int64 `json:"time"`
	Area               map[int64][]int64 `json:"area"`
	LocationArea       map[int64][]int64 `json:"locationArea"`
	AllArea            map[int64][]int64 `json:"allArea"`
	MobileOperator     struct {
		Codes []string `json:"codes"`
	} `json:"mobileOperator"`
	IndustryOne   string   `json:"industry1"`
	IndustryTwo   string   `json:"industry2"`
	IndustryThree []string `json:"industry3"`
	CrowdInclude  []string `json:"orientationCrowd"`
	CrowdExclude  []string `json:"excludeCrowd"`
	Interest      []int64  `json:"interest"`
	CrowdPaid     int64    `json:"crowdPaid"`
}

type AdCreative struct {
	CreativeID      uint32 `json:"creative_id"`
	Version         int64  `json:"version"`
	TemplateName    string `json:"template_name"`
	TemplateID      int64  `json:"template_id"`
	NewTemplateName string `json:"new_template_name"`
	NewTemplateID   int64  `json:"new_template_id"`
}

type SearchWord struct {
	Word         string  `json:"word"`
	Bid          float64 `json:"bid"`
	MatchPattern int     `json:"match_pattern"`
}

type SearchBidCoefficient struct {
	Fuzzy       float64 `json:"fuzzy"`
	Exact       float64 `json:"exact"`
	ContentPage float64 `json:"content_page"`
}

type DPAInfo struct {
	CommodityLibrary int64 `json:"commodityLibrary"`
	StrategyID       int64 `json:"strategyId"`
	CategoryID       int64 `json:"categoryId"`
	SubCategoryID    int64 `json:"subCategoryId"`
	ThirdCategoryID  int64 `json:"thirdCategoryId"`
}
