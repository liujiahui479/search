package item

import (
	"context"
	"slices"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type Item struct {
	DocID           model.FrameUniqueID
	CostType        int8
	ProductType     int
	IndustryID      int64
	FilterReason    string
	DynamicAbstract string

	RtaIsBidding *bool

	Promotion *promotion.Promotion
	Creative  *promotion.Creative

	Content  *ContentData
	Business *BusinessData

	Recall        *RecallSet
	Prediction    Prediction
	Ranking       *RankingData
	Bill          *Billing
	Titles        []*Title
	OriginalTitle *Title
	Title         *Title

	ColdStart *ColdStartData

	PredictInfo         *PredictInfo
	StrategyInfo        *StrategyInfo
	SearchInfo          *SearchInfo
	PreRankPredictInfo  *PredictInfo
	PreRankStrategyInfo *StrategyInfo
}

func (i *Item) GetContent() *ContentData {
	if i != nil && i.Content != nil {
		return i.Content
	}

	return &ContentData{}
}

func (i *Item) GetBusiness() *BusinessData {
	if i != nil && i.Business != nil {
		return i.Business
	}

	return &BusinessData{}
}

func (i *Item) GetPromotion() *promotion.Promotion {
	if i != nil && i.Promotion != nil {
		return i.Promotion
	}

	return &promotion.Promotion{}
}

func (i *Item) GetCreative() *promotion.Creative {
	if i != nil && i.Creative != nil {
		return i.Creative
	}

	return &promotion.Creative{}
}

func (i *Item) GetColdStart() *ColdStartData {
	if i != nil && i.ColdStart != nil {
		return i.ColdStart
	}

	return &ColdStartData{}
}

func (i *Item) GetPredictInfo() *PredictInfo {
	if i != nil && i.PredictInfo != nil {
		return i.PredictInfo
	}

	return &PredictInfo{}
}

func (i *Item) GetStrategyInfo() *StrategyInfo {
	if i != nil && i.StrategyInfo != nil {
		return i.StrategyInfo
	}

	return &StrategyInfo{}
}

func (i *Item) GetSearchInfo() *SearchInfo {
	if i != nil && i.SearchInfo != nil {
		return i.SearchInfo
	}

	return &SearchInfo{}
}

func (i *Item) GetRanking() *RankingData {
	if i != nil && i.Ranking != nil {
		return i.Ranking
	}

	return &RankingData{}
}

func (i *Item) GetBill() *Billing {
	if i != nil && i.Bill != nil {
		return i.Bill
	}

	return &Billing{}
}

func (i *Item) GetRecall() *RecallSet {
	if i != nil && i.Recall != nil {
		return i.Recall
	}

	return &RecallSet{}
}

type FilterInfo struct {
	Whether int64  `json:"whether_filter"`
	Season  string `json:"filter_season"`
}

type RecallSet struct {
	Types                   []RecallType `json:"recall_types"`
	Level                   int
	DeliverRatio            float64 `json:"recall_deliver_ratio"`
	PreciseRankDeliverRatio float64 `json:"precise_rank_deliver_ratio"`
}

func (i *Item) IsSimRecallType() bool {
	return slices.Contains(i.GetRecall().Types, RecalltypeSim)
}

func (i *Item) HasWildcardTitle() bool {
	return i.GetBusiness().MatchedWildcardTitle != nil
}

func (i *Item) GetMatchCrowds() string {
	return strings.Join(i.GetBusiness().MatchCrowds, ",")
}

type Title struct {
	ID            string
	ContentDoc    model.FrameUniqueID
	QuestionID    int64
	Score         float64
	PlugCtr       float64
	Title         string
	Desc          string
	TitleSource   int8
	IsDynamic     int
	SelectType    int
	BertEmbedding []float64 `json:"-"`
	Segment       []byte    `json:"-"`
	CacheID       string
	Relation      *Relation
	TitleType     int8
}

const (
	TitleSourceWildcard      int8 = 10
	TitleSourceOrigin        int8 = 0
	TitleSourceAlgoOld       int8 = 1
	TitleSourceChatgpt       int8 = 2
	TitleSourceChatgptWhite  int8 = 3
	TitleSourceManualInput   int8 = 4
	TitleSourceChatgptBlack1 int8 = 5
	TitleSourceChatgptBlack2 int8 = 6
	TitleSourceZhiHaiTu      int8 = 7
	TitleSourceAlgo          int8 = 8
)

const (
	originTitle  = 0
	DynamicTitle = 1
)

func (t *Title) IsDyn() bool { return t.IsDynamic == DynamicTitle }

func (t *Title) IsWildcardTitle() bool {
	return t.TitleSource == TitleSourceWildcard
}

type OcpcPredictResult struct {
	BidPrice float64
	Extra    string
}

type NobidData struct {
	AlgNobidData *NobidCreative
	ClickPrice   float64
	PreRankVal   float64
}

type NobidCreative struct {
	InitBid      int64
	BudgetFactor float64
}

type Relation struct {
	RelPredicted        bool
	RelationScore       float64
	CosineRelationScore float64

	Reason string

	RelFsCorrect bool

	IsFromCache bool

	IsSameRelModel bool

	ContentRelateScore float64

	TCRelateScore float64
}

type Prediction struct {
	ModelName    string
	ModelVersion string

	Ctr float64
	Cvr float64

	OrderCvr       float64
	DeepCvr        float64
	DeepCvrLevel   int
	ValidRead      float64
	PosInteraction float64
	ClueDeepCvr    float64

	OcpxCtr float64
	OcpxCvr float64

	OcpcBf float64

	VoteUp      float64
	VoteDown    float64
	Collect     float64
	Share       float64
	Create      float64
	Comment     float64
	Thank       float64
	Followee    float64
	BidWeight   float64
	NegFeedback float64

	CpmThreshold    float64
	CtrThreshold    float64
	HistoryPDvr     float64
	HistoryOrderCvr float64

	PrerankModelName    string
	PrerankModelVersion string

	PrerankCtr float64
	PrerankCvr float64

	PrerankOrderCvr float64
	PrerankDeepCvr  float64

	PrerankClueDvr  float64
	PrerankOcpxCtr  float64
	PrerankOcpxCvr  float64
	PrerankRelScore float64

	PrerankRelevanceScore float32

	PrerankFinish      float64
	PrerankInteraction float64
}

type PredictInfo struct {
	Ctr               float64 `json:"ctr,omitempty"`
	OcpxCtr           float64 `json:"ocpx_ctr,omitempty"`
	OcpxCvr           float64 `json:"ocpx_cvr,omitempty"`
	DeepCvr           float64 `json:"deep_cvr,omitempty"`
	OriginalECpm      float64 `json:"original_ecpm,omitempty"`
	OriginalECpmIndex int64   `json:"original_ecpm_index,omitempty"`
	PureECpm          float64 `json:"pure_ecpm,omitempty"`
	PureECpmIndex     int64   `json:"pure_ecpm_index,omitempty"`
	PostEcpm          float64 `json:"post_ecpm,omitempty"`
	PostECpmIndex     int64   `json:"post_ecpm_index,omitempty"`
	NegFeedback       float64 `json:"neg_feedback,omitempty"`
	AdBidPrice        float64 `json:"ad_bid_price,omitempty"`
	AdConversionPrice float64 `json:"ad_conversion_price,omitempty"`
}

type SearchInfo struct {
	RelationScore    map[string]float64 `json:"relation_score,omitempty"`
	MaxRelationScore float64            `json:"max_relation_score,omitempty"`
}

type StrategyInfo struct {
}

func (i *Item) FillPredictInfo(ctx context.Context) {
	i.PredictInfo = &PredictInfo{

		Ctr:               i.Prediction.Ctr,
		OcpxCtr:           i.Prediction.OcpxCtr,
		OcpxCvr:           i.Prediction.OcpxCvr,
		AdBidPrice:        i.Promotion.AdSearchBidPrice,
		AdConversionPrice: i.Bill.OcpcConvPirce,
	}
}

func (i *Item) FillPreRankPredictInfo(ctx context.Context) {
	i.PreRankPredictInfo = &PredictInfo{
		Ctr:               i.Prediction.PrerankCtr,
		OcpxCtr:           i.Prediction.PrerankOcpxCtr,
		OcpxCvr:           i.Prediction.PrerankOcpxCvr,
		AdBidPrice:        i.Bill.PrerankBidPrice,
		AdConversionPrice: i.Bill.OcpcConvPirce,
		OriginalECpm:      i.Ranking.PrerankOriginalECpm,
		PostEcpm:          i.Ranking.PrerankEcpm,
	}
}

func (i *Item) FillStrategyInfo(ctx context.Context) {

	i.StrategyInfo = &StrategyInfo{}
}

func (i *Item) FillSearchInfo(ctx context.Context) {
	searchInfo := &SearchInfo{}

	maxRelationScore := 0.0
	relationScoreMap := make(map[string]float64, len(i.Titles))
	for _, title := range i.Titles {
		if title.Relation != nil {
			if title.Relation.RelationScore > maxRelationScore {
				maxRelationScore = title.Relation.RelationScore
			}
			relationScoreMap[title.ID] = title.Relation.RelationScore
		}
	}
	searchInfo.RelationScore = relationScoreMap
	searchInfo.MaxRelationScore = maxRelationScore
	i.SearchInfo = searchInfo
}

func DocTypeToString(docType content.DocType_Type) string {
	switch docType {
	case content.DocType_Answer:
		return "answer"
	case content.DocType_Article:
		return "post"
	case content.DocType_ZVideo:
		return "zvideo"
	case content.DocType_Pin:
		return "pin"
	default:
		return "unknown"
	}
}
