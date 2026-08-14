package msgmodel

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	bussinessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	model "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type AdMsg struct {
	MsgID                      int64  `json:"msg_id"`
	MsgVersion                 int64  `json:"msg_version"`
	MsgType                    string `json:"msg_type"`
	AdID                       int64  `json:"ad_id"`
	MsgTime                    int64  `json:"msg_time"`
	CampaignID                 int64  `json:"campaign_id"`
	UserID                     int64  `json:"user_id"`
	AgentID                    int64  `json:"agent_id"`
	AdName                     string `json:"ad_name"`
	TemplateName               string `json:"template_name"`
	DateBegin                  string `json:"date_begin"`
	DateEnd                    string `json:"date_end"`
	Status                     int64  `json:"status"`
	ZoneIDs                    string `json:"zone_ids"`
	PositionIDs                string `json:"position_ids"`
	BidType                    int64  `json:"bid_type"`
	SearchBidType              int64  `json:"search_bid_type"`
	Price                      int64  `json:"price"`
	CampaignDailyBudget        int64  `json:"campaign_daily_budget"`
	UserDailyBudget            int64  `json:"user_daily_budget"`
	ProductID                  int64  `json:"product_id"`
	CampaignServingLevel       string `json:"campaign_serving_level"`
	UserServingLevel           string `json:"user_serving_level"`
	ZmServingLevel             string `json:"zm_serving_level"`
	CreativeTargeting          string `json:"creative_targeting"`
	TargetType                 string `json:"target_type"`
	TemplateID                 int64  `json:"template_id"`
	NewTemplateID              int64  `json:"new_template_id"`
	NewTemplateName            string `json:"new_template_name"`
	AdUpdateTime               int64  `json:"ad_update_time"`
	Targeting                  string `json:"targeting"`
	ZoneBidFactor              string `json:"zone_bid_factor"`
	ContentTarget              int64  `json:"content_target"`
	BizType                    int64  `json:"biz_type"`
	IndustryID                 int64  `json:"industry_id"`
	UserIndustryID             int64  `json:"user_industry_id"`
	SearchBidPrice             int64  `json:"search_bid"`
	ConversionPrice            int64  `json:"conversion_price"`
	SearchConversionPrice      int64  `json:"search_conversion_price"`
	OcpxStatus                 int    `json:"ocpc_status"`
	SearchOcpxStatus           int    `json:"search_ocpc_status"`
	TrafficSource              int    `json:"traffic_source"`
	MediaType                  string `json:"media_type"`
	OcpxGoal                   int    `json:"ocpx_goal"`
	SearchOcpxGoal             int    `json:"search_ocpx_goal"`
	EcpcStatus                 int    `json:"ecpc_status"`
	SearchUniversalAdvertising int    `json:"search_universal_advertising"`
	ProductName                string `json:"product_name"`
	ProductParentID            int64  `json:"product_parent_id"`
	ProductParentName          string `json:"product_parent_name"`
	CancelPauseTime            string `json:"cancel_pause_time"`
	EcommerceTaskType          string `json:"ecommerce_task_type"`
	CreativeList               string `json:"creative_list"`
	IndexStatus                int8   `json:"index_status"`
	ServiceProvider            int    `json:"service_provider"`

	Ct            *CreativeMsg `json:"-"`
	transferError error        `json:"-"`
}

func (a *AdMsg) MustGetPromotionZoneIDs() []int {
	var pZoneIDs []int
	zoneIDs := a.MustGetZoneIDsFD()
	for _, zoneID := range zoneIDs {
		switch int(zoneID) {
		case Answer2:
			pZoneIDs = append(pZoneIDs, Answer2)
		case TS6:
			pZoneIDs = append(pZoneIDs, TS6)
		case Ad105:
			pZoneIDs = append(pZoneIDs, Ad105)
		case Ad8:
			pZoneIDs = append(pZoneIDs, Ad8)
		case Search:
			pZoneIDs = append(pZoneIDs, Search)
		case Question:
			pZoneIDs = append(pZoneIDs, Question)
		case AnswerRecommend:
			pZoneIDs = append(pZoneIDs, AnswerRecommend)
		case Article:
			pZoneIDs = append(pZoneIDs, Article)
		case ZOCA:
			pZoneIDs = append(pZoneIDs, ZOCA)
		case Video:
			pZoneIDs = append(pZoneIDs, Video)
		case Billboard3:
			pZoneIDs = append(pZoneIDs, Billboard3)
		case Billboard8:
			pZoneIDs = append(pZoneIDs, Billboard8)
		case Billboard20:
			pZoneIDs = append(pZoneIDs, Billboard20)
		case Billboard25:
			pZoneIDs = append(pZoneIDs, Billboard25)
		case BaiduApplet:
			pZoneIDs = append(pZoneIDs, BaiduApplet)
		case SearchFixed:
			pZoneIDs = append(pZoneIDs, SearchFixed)
		case BillboardHot:
			pZoneIDs = append(pZoneIDs, BillboardHot)
		case EveryoneSeeing:
			pZoneIDs = append(pZoneIDs, EveryoneSeeing)
		case QuestionNatural:
			pZoneIDs = append(pZoneIDs, QuestionNatural)
		case AdQuestion:
			pZoneIDs = append(pZoneIDs, AdQuestion)
		case TopStoryPC:
			pZoneIDs = append(pZoneIDs, TopStoryPC)
		case TopStoryM:
			pZoneIDs = append(pZoneIDs, TopStoryM)
		case Increase:
			pZoneIDs = append(pZoneIDs, Increase)
		case PcAnswerFeed:
			pZoneIDs = append(pZoneIDs, PcAnswerFeed)
		case PcArticleBottom:
			pZoneIDs = append(pZoneIDs, PcArticleBottom)
		case Follow:
			pZoneIDs = append(pZoneIDs, Follow)
		default:
			log.Errorf(context.Background(), "MustGetPromotionZoneIDs adID: %d, msgID: %d, unknow zone id: %d", a.AdID, a.MsgID, zoneID)
		}
	}
	return pZoneIDs
}

func (a *AdMsg) GetDateBeginTS() int64 {
	sts := a.DateBegin + " 00:00:00"
	return ConvertDateStringToTS(sts)
}

func (a *AdMsg) GetDateEndTS() int64 {
	if a.DateEnd == "" {
		return 0
	}
	ets := a.DateEnd + " 23:59:59"
	return ConvertDateStringToTS(ets)
}

func (a *AdMsg) GetCancelPauseTimeTS() int64 {
	sts := a.CancelPauseTime + " 00:00:00"
	return ConvertDateStringToTS(sts)
}

func (a *AdMsg) MustGetCampaignServingLevelFD() map[string]int64 {
	r := make(map[string]int64)
	err := json.Unmarshal([]byte(a.CampaignServingLevel), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) GetServingLevels() map[string]int {
	csl := make(map[string]int)
	err := json.Unmarshal([]byte(a.CampaignServingLevel), &csl)
	a.setTransferErr(err)

	usl := make(map[string]int)
	err = json.Unmarshal([]byte(a.UserServingLevel), &usl)
	a.setTransferErr(err)

	for k, v := range usl {
		if csl[k] > v {
			usl[k] = csl[k]
		}
	}
	return usl
}

func (a *AdMsg) GetCurrentCampaignServingLevel() int64 {
	now := time.Now()
	nowDateStr := ConvertTimeToDateString(now)
	levelMap := a.MustGetCampaignServingLevelFD()
	if v, ok := levelMap[nowDateStr]; ok {
		return v
	}
	return ServinglevelNoflow
}

func (a *AdMsg) MustGetUserServingLevelFD() map[string]int64 {
	r := make(map[string]int64)
	err := json.Unmarshal([]byte(a.UserServingLevel), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) GetCurrentUserServingLevel() int64 {
	now := time.Now()
	nowDateStr := ConvertTimeToDateString(now)
	levelMap := a.MustGetUserServingLevelFD()
	if v, ok := levelMap[nowDateStr]; ok {
		return v
	}
	return ServinglevelNoflow
}

func (a *AdMsg) MustGetCurrentZmServingLevelFD() map[string]int64 {
	r := make(map[string]int64)
	err := json.Unmarshal([]byte(a.ZmServingLevel), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) GetCurrentZmServingLevel() int64 {
	now := time.Now()
	nowDateStr := ConvertTimeToDateString(now)
	levelMap := a.MustGetCurrentZmServingLevelFD()
	if v, ok := levelMap[nowDateStr]; ok {
		return v
	}
	return ServinglevelNoflow
}

func (a *AdMsg) GetCurrentServingLevel() int64 {
	csl := a.GetCurrentCampaignServingLevel()
	usl := a.GetCurrentUserServingLevel()
	if csl >= usl {
		return csl
	} else {
		return usl
	}
}

func (a *AdMsg) GetZocaServingLevels() map[string]int {
	levelMap := a.GetServingLevels()
	zocaLevelMap := a.MustGetCurrentZmServingLevelFD()

	for date, level := range levelMap {
		if zocaLevel, ok := zocaLevelMap[date]; ok && int(zocaLevel) > level {
			levelMap[date] = int(zocaLevel)
		}
	}

	return levelMap
}

func (a *AdMsg) GetCurrentZocaServingLevel() int64 {

	csl := a.GetCurrentServingLevel()
	zsl := a.GetCurrentZmServingLevel()
	if csl >= zsl {
		return csl
	} else {
		return zsl
	}
}

func (a *AdMsg) MustGetTargetingFD() map[string]interface{} {
	r := make(map[string]interface{})
	err := json.Unmarshal([]byte(a.Targeting), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) flattenArea(area map[string]interface{}) string {
	if len(area) == 0 {
		return ""
	}
	var r []string
	for k, v := range area {
		fv, _ := v.([]interface{})
		if len(fv) == 0 {
			r = append(r, k)
		} else {
			for _, i := range fv {
				r = append(r, strconv.FormatInt(int64(i.(float64)), 10))
			}
		}
	}
	return strings.Join(r, ",")
}

func (a *AdMsg) MustGetTargeting() string {
	if len(a.Targeting) == 0 {
		return ""
	}
	r := a.MustGetTargetingFD()
	t := make(map[string]interface{})
	if locationArea, ok := r["locationArea"]; ok {
		tmp := a.flattenArea(locationArea.(map[string]interface{}))
		t["live_area"] = tmp
	}
	if area, ok := r["area"]; ok {
		tmp := a.flattenArea(area.(map[string]interface{}))
		t["area"] = tmp
	}
	if allArea, ok := r["allArea"]; ok {
		tmp := a.flattenArea(allArea.(map[string]interface{}))
		if len(tmp) != 0 {
			t["area"] = tmp
			t["live_area"] = tmp
		}
	}
	m, err := json.Marshal(t)
	a.setTransferErr(err)
	return string(m)
}

func (a *AdMsg) MustGetZoneIDsFD() []int64 {
	var r []int64
	err := json.Unmarshal([]byte(a.ZoneIDs), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) MustGetZoneIDs() string {
	return SliceToString(a.MustGetZoneIDsFD(), ",")
}

func (a *AdMsg) MustGetZoneIDsFromPZoneIDs() string {
	ids := a.MustGetPromotionZoneIDs()
	return SliceToString(ids, ",")
}

func (a *AdMsg) MustGetPositionIDsFD() []int64 {
	var r []int64
	err := json.Unmarshal([]byte(a.PositionIDs), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) MustGetPositionIDs() string {
	return SliceToString(a.MustGetPositionIDsFD(), ",")
}

func (a *AdMsg) MustMediaTypeIDsFD() []int64 {
	var r []int64
	if a.MediaType == "" {
		return r
	}
	err := json.Unmarshal([]byte(a.MediaType), &r)
	a.setTransferErr(err)
	return r
}

func (a *AdMsg) MustMediaTypeIDs() string {
	return SliceToString(a.MustMediaTypeIDsFD(), ",")
}

func (a *AdMsg) GetSourceType() int64 {
	var caseOne int64 = 1
	var caseTwo int64 = 2
	switch a.BizType {
	case caseOne:
		return int64(PromotionsourceXg)
	case caseTwo:
		return int64(PromotionsourceTS)
	default:
		return int64(PromotionsourceXg)
	}
}

func (a *AdMsg) GetZoneIDsMap() map[int64]struct{} {
	zoneIDMap := make(map[int64]struct{})
	ids := a.MustGetPromotionZoneIDs()
	for _, id := range ids {
		zoneIDMap[int64(id)] = struct{}{}
	}
	return zoneIDMap
}

func (a *AdMsg) GetMediaTypeMap() map[int64]struct{} {
	meidaMap := make(map[int64]struct{})
	ids := a.MustMediaTypeIDsFD()
	for _, id := range ids {
		meidaMap[id] = struct{}{}
	}
	return meidaMap
}

func (a *AdMsg) GetMinBudget() float64 {
	return math.Min(float64(a.CampaignDailyBudget), float64(a.UserDailyBudget))
}

func (a *AdMsg) setTransferErr(err error) {
	if err != nil {
		a.transferError = err
	}
}

func (a *AdMsg) GetTransferErr() error {
	return a.transferError
}

func (a *AdMsg) isDeliverZone(zoneID int64) bool {
	for _, id := range a.MustGetZoneIDsFD() {
		if id == zoneID {
			return true
		}
	}
	return false
}

func (a *AdMsg) HandleOcpxGoalZone() {
	if !(a.BidType == int64(model.CostTypeOCPX) &&
		(a.OcpxGoal == int(bussinessAd.OcpxGoalEnum_VALID_VIEW) || a.OcpxGoal == int(bussinessAd.OcpxGoalEnum_INTERACTIVE))) {
		return
	}

	if !a.isDeliverZone(int64(TS6)) {
		return
	}

	newBidFactors, newZoneIDs, err := a.buildOcpcZone(a.isDeliverZone(int64(Search)))
	if err != nil {
		return
	}

	a.ZoneBidFactor = newBidFactors
	a.ZoneIDs = newZoneIDs
}

func (a *AdMsg) buildOcpcZone(isDeliverSearch bool) (string, string, error) {
	var originZoneBidFactors []*model.ZoneBidFactor
	err := json.Unmarshal([]byte(a.ZoneBidFactor), &originZoneBidFactors)
	if err != nil {
		return "", "", err
	}

	valids := make(map[int64]int64, 2)
	factors := make(map[int64]int64, 2)
	for _, zbf := range originZoneBidFactors {
		if zbf.ZoneID == int64(TS6) || zbf.ZoneID == int64(Search) {
			valids[zbf.ZoneID] = zbf.Valid
			factors[zbf.ZoneID] = zbf.Factor
		}
	}

	newZoneBidFactors := []*model.ZoneBidFactor{
		&model.ZoneBidFactor{
			Valid:  valids[int64(TS6)],
			ZoneID: int64(TS6),
			Factor: factors[int64(TS6)],
		},
	}
	zoneIDs := []int{TS6}
	if isDeliverSearch {
		newZoneBidFactors = append(newZoneBidFactors, &model.ZoneBidFactor{
			Valid:  valids[int64(Search)],
			ZoneID: int64(Search),
			Factor: factors[int64(Search)],
		})
		zoneIDs = append(zoneIDs, Search)
	}

	strBidFactors, err := json.Marshal(newZoneBidFactors)
	if err != nil {
		err = fmt.Errorf("marshal bidFactors: %+v, err: %+v", newZoneBidFactors, err)
		return "", "", err
	}

	strZoneIDs, err := json.Marshal(zoneIDs)
	if err != nil {
		err = fmt.Errorf("marshal zoneIDs: %+v, err: %+v", zoneIDs, err)
		return "", "", err
	}

	return string(strBidFactors), string(strZoneIDs), nil
}
