package promotion

import "git.in.zhihu.com/ad-engine/tower/maga/model/zone"

const (
	SourceSelfHelp      int8 = 1
	SourceXg            int8 = 2
	SourceSelfSelection int8 = 3
	SourceTS            int8 = 4
)

const (
	TrafficSourceNone    = 0
	TrafficSourceInSite  = 1
	TrafficSourceOutSite = 2
)

const (
	CostTypeCPC   = 0
	CostTypeCPM   = 1
	CostTypeOCPC  = 2
	CostTypeCPA   = 3
	CostTypeOCPX  = 5
	CostTypeNobid = 6
)

const (
	OcpcStatusOneStage    = 0
	OcpcStatusSecondStage = 1
)

const (
	MinBidPrice           = 25
	MinBidPriceV2         = 35
	MinBidPriceTS         = 200
	MinZocaBrightBidPrice = 10
)

const (
	XgFqAll = iota
	XgFqMost
	XgFqHalf
	XgFqLimit
	XgFgQuit
)

const (
	ZocaFqQuit = 76
)

const (
	RecallLevelUnknown = iota
	RecallLevel1
	RecallLevel2
	RecallLevel3
	RecallLevel4
	RecallLevel5
)

const (
	ZPlusProductTypeBoot                = 1
	ZPlusProductTypeSearchKeyword       = 2
	ZPlusProductTypeSearchOcpcUniversal = 3
)

const (
	SearchUniversalAdvertising       = 1
	SearchAdvertiseTypeCPC           = 1
	SearchAdvertiseTypeOCPC          = 2
	SearchAdvertiseTypeOcpcUniversal = 3
	SearchAdvertiseTypeOcpcUnSwCPC   = 4
	SearchAdvertiseTypeOcpcSwCPC     = 5
)

const (
	OcpxTypeNONE = 0
	OcpxTypeOCPC = 1
)

type Promotion struct {
	CostType          int8           `redis:"cost_type"`
	ServingLevel      int8           `redis:"serving_level"`
	ZocaServingLevel  int8           `redis:"zoca_serving_level"`
	Status            int8           `redis:"status"`
	Source            int8           `redis:"source"`
	TrafficSource     int8           `redis:"traffic_source"`
	OcpxType          int8           `redis:"ocpx_status"`
	ID                string         `redis:"pt"`
	ZoneIDs           string         `redis:"zone_ids"`
	PositionIDs       string         `redis:"position_ids"`
	TemplateName      string         `redis:"template_name"`
	AdvertiserID      int64          `redis:"advertiser_id"`
	AgentID           int64          `redis:"agent_id"`
	CampID            int64          `redis:"campaign_id"`
	AdID              int64          `redis:"ad_id"`
	ProductID         int64          `redis:"product_id"`
	ProductName       string         `redis:"product_name"`
	StartTime         int64          `redis:"start_time"`
	EndTime           int64          `redis:"end_time"`
	PlanPv            int64          `redis:"plan_pv"`
	BidPrice          float64        `redis:"bid_price"`
	SearchBidPrice    float64        `redis:"search_bid_price"`
	AdBidPrice        float64        `redis:"bid_price"`
	AdSearchBidPrice  float64        `redis:"search_bid_price"`
	ServingLevels     map[string]int `redis:"serving_levels"`
	ZocaServingLevels map[string]int `redis:"zoca_serving_levels"`

	BidFactors                 map[int64]ZoneBidFactor `redis:"zone_bid_factor"`
	ContentTarget              string                  `redis:"content_target"`
	ZoneIDMap                  map[int64]struct{}      `redis:"zone_ids"`
	IndustryID                 int64                   `redis:"industry_id"`
	UserIndustryID             int64                   `redis:"user_industry_id"`
	Budget                     float64                 `redis:"budget"`
	OcpxPrice                  float64                 `redis:"conversion_price"`
	AdOcpxPrice                float64
	OcpxGoal                   int64              `redis:"ocpx_goal"`
	MediaTypeMap               map[int64]struct{} `redis:"media_type"`
	AreaTarget                 AreaTarget         `redis:"targeting"`
	MediaType                  []int64            `redis:"media_type"`
	Targeting                  Targeting          `redis:"target"`
	SearchCostType             int8               `redis:"search_cost_type"`
	SearchOcpxPrice            float64            `redis:"search_conversion_price"`
	SearchOcpxGoal             int64              `redis:"search_ocpx_goal"`
	SearchOcpxType             int64              `redis:"search_ocpx_status"`
	BootState                  int64              `redis:"boot_info_state"`
	BootID                     int64              `redis:"boot_id"`
	IsBoot                     bool
	EcpcStatus                 int8           `redis:"ecpc_status"`
	SearchUniversalAdvertising int8           `redis:"search_universal_advertising"`
	SearchMaskKeywords         []*MaskKeyword `redis:"search_mask_keywords"`
	ProductParentID            int64          `redis:"product_parent_id"`
	ProductParentName          string         `redis:"product_parent_name"`
	CancelPauseTimeUnix        int64          `redis:"cancel_pause_time_unix"`
	ServiceProvider            int            `redis:"service_provider"`
}

func (p *Promotion) IsSearchOcpcSecond() bool {
	return p.SearchCostType == CostTypeOCPX && p.SearchOcpxType == int64(OcpxTypeOCPC) && p.SearchOcpxPrice > 0
}

func (p *Promotion) GetCostTypeByZoneID(zoneID int64) int8 {
	if zoneID == zone.AdZoneSearch {
		return p.SearchCostType
	}
	return p.CostType
}

func (p *Promotion) GetCpcBidPriceByZoneID(zoneID int64) float64 {
	if zoneID == zone.AdZoneSearch {
		return p.SearchBidPrice
	}
	return p.BidPrice
}

func (p *Promotion) IsSearchUniversalAdvertising() bool {
	return p.SearchUniversalAdvertising == SearchUniversalAdvertising
}

func (p *Promotion) GetOcpxGoal(zoneID int64) int64 {
	if zoneID == zone.AdZoneSearch {
		return p.SearchOcpxGoal
	}
	return p.OcpxGoal
}

func (p *Promotion) EnableIntelligentTime() bool {
	return p.Targeting.IntelligentTimeStatus == 1
}

func (p *Promotion) IsOpenEcpc() bool {
	return p.EcpcStatus != 0
}

func (p *Promotion) IsNobid() bool {
	return p.CostType == CostTypeNobid
}

func (p *Promotion) IsOcpcFirst() bool {
	return p.CostType == CostTypeOCPX && p.OcpxType == int8(OcpxTypeNONE)
}

func (p *Promotion) IsOcpcSecond() bool {
	return p.CostType == CostTypeOCPX && p.OcpxType == int8(OcpxTypeOCPC)
}

type MaskKeyword struct {
	SearchKeywordID int64  `json:"search_keyword_id"`
	Keyword         string `json:"keyword"`
	MatchType       uint8  `json:"match_type"`
}

type TargetInfo struct {
	Area     string `json:"area"`
	LiveArea string `json:"live_area"`
}

type AreaTarget struct {
	Area     map[string]struct{}
	LiveArea map[string]struct{}
}
