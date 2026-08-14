package context

import (
	"time"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	query_profile "git.in.zhihu.com/pb-go/search-proto/query-profile"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	deliverxCreative "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/deliverxdb/creative"
)

type Context struct {
	RequestID string
	UUID      string
	Source    int64
	TopicIDs  string
	Limit     int

	ActionType  string
	RequestTime time.Time
	DeliverTime time.Time
	Industry    string
	RandNum     int64
	IsCost      string

	XExternalSource string

	HyperExpHitDetail map[string]string

	LoadedQueue []*ContentInfo

	AdLoad                        float64
	ReqPercent                    int `json:"req_percent"`
	ZoneViewdCnt                  int `json:"zone_viewed_num"`
	UserOrientationPluginClickCnt int `json:"user_orientation_plugin_click_num"`

	RequestStartIndex int64
	SecondBrush       bool

	NatureRecall *NatureRecall

	Features *FeatureSet

	Recall *RecallSet

	Metrics *MetricsData

	Internal *InternalData

	RecallLogTracing *Tracing
}

type FeatureSet struct {
	BlackList *serving.BlackList

	QueryInfo  *QueryInfo
	ReqFeature *feature.ContextInfo
	ReqContent *feature.ContentInfo

	SearchWordBayesL1Str string
	ContentsStr          string

	nextVideoInfo   *NextVideo
	nextArticleInfo *NextArticle
}

type TagItem struct {
	ID    int32
	Score float64
}

type NextVideo struct {
	CurrentZvideoInfo VideoInfo
	LastViewZvideos   []VideoInfo
}

type VideoInfo struct {
	ZvideoID     int64
	TopicIds     []int64
	CategorL1V6  []*TagItem
	CategoryL2V6 []*TagItem
	AiEmbedding  []float64
}

type ArticleInfo struct {
	ArticleID    int64
	TopicIds     []int64
	CategorL1V6  []*TagItem
	CategoryL2V6 []*TagItem
	AiEmbedding  []float64
}

type NextArticle struct {
	CurrentArticleInfo ArticleInfo
}

type RecallSet struct {
	TruncateNum int                      `json:"recall_truncate_num"`
	CountMap    map[macro.RecallType]int `json:"retrieval_request_map"`
	CutMap      map[macro.RecallType]int `json:"retrieval_cut_map"`
}
type InternalData struct {
	Detail        map[string]int64               `json:"recall_detail"`
	ECPMRankItems []*model.FrameItem             `json:"ecpm_rank_items"`
	LowEcpmItems  map[macro.ContentUnit]struct{} `json:"retrieval_low_ecpm_filter"`

	DeliverX               []string
	DeliverXCreatives      []*deliverxCreative.Value
	DeliverXCreativeTime   map[int64]int64
	DeliverXContentTime    map[model.FrameUniqueID]int64
	DeliverXProductTime    map[int64]int64
	OriginalEcpms          []float64
	RecallItems            []*model.FrameItem
	PredictItems           []*model.FrameItem
	PrerankItems           []*model.FrameItem
	RankRelevanceScoreData []map[string]interface{}
	UserThemeScores        map[int64]float64
}

type MetricsData struct {
	RecallContentNum       int `json:"recall_content_num"`
	RecallCreativeNum      int `json:"recall_creative_num"`
	PassPreRankTruncateNum int `json:"pass_pre_rank_truncate_num"`
	PassPreFilterTop160Num int `json:"pass_pre_filter_top160_num"`
	PassPreFilterNum       int `json:"pass_pre_filter_num"`
	PassGeneralFilterNum   int `json:"pass_general_filter_num"`
	PassECpmFilterNum      int `json:"pass_ecpm_filter_num"`
	CPCnt                  int `json:"cp_count"`
	JPCnt                  int `json:"jp_count"`
	CPScoreCnt             int `json:"cp_score_num"`
	JPScoreCnt             int `json:"jp_score_num"`
	DeliverCnt             int `json:"deliver_count"`
}

func (c *Context) AddRecallItems(items []*model.FrameItem) {
	if c.Internal == nil {
		c.Internal = &InternalData{}
	}
	if c.Internal.RecallItems == nil {
		c.Internal.RecallItems = make([]*model.FrameItem, 0, len(items))
	}
	c.Internal.RecallItems = append(c.Internal.RecallItems, items...)
}

func (c *Context) AddPredictItems(items []*model.FrameItem) {
	if c.Internal == nil {
		c.Internal = &InternalData{}
	}
	if c.Internal.PredictItems == nil {
		c.Internal.PredictItems = make([]*model.FrameItem, 0, len(items))
	}

	c.Internal.PredictItems = append(c.Internal.PredictItems, items...)
}

func (c *Context) SetUserThemeScores(scores map[int64]float64) {
	if c.Internal == nil {
		c.Internal = &InternalData{}
	}
	c.Internal.UserThemeScores = scores
}

func (c *Context) GetUserThemeScores() map[int64]float64 {
	if c == nil || c.Internal == nil {
		return nil
	}
	return c.Internal.UserThemeScores
}

type QueryDomainType int

const (
	QueryDomainUnknown          QueryDomainType = 0
	QueryDomainTypeHeadStrong   QueryDomainType = 1
	QueryDomainTypeCommonStrong QueryDomainType = 2
)

type QueryInfo struct {
	Query                     string
	PrerankQueryEmbedding     []float32
	PrerankModelNameVersion   string
	Segments                  []string
	BertEmbedding64d          []float64
	BertEmbedding128d         []float64
	MainQueryTerm             string
	QueryProfile              *query_profile.QueryProfile
	KeXinQueryProfileBytes    []byte
	UnmarshalQueryInfoSuccess bool
	QueryTerm                 string
	DocID                     *content.DocIdentity
	AnswerID                  int64
	DomainType                QueryDomainType
	MatchedTopQuery           []string
}

func (q *QueryInfo) IsStrongDomainType() bool {
	return q.DomainType == QueryDomainTypeHeadStrong || q.DomainType == QueryDomainTypeCommonStrong
}

func (q *QueryInfo) IsHeadStrong() bool {
	return q.DomainType == QueryDomainTypeHeadStrong
}

func (q *QueryInfo) IsCommonStrong() bool {
	return q.DomainType == QueryDomainTypeCommonStrong
}

func (q *QueryInfo) IsTopQuery() bool {
	return len(q.MatchedTopQuery) > 0
}

type NatureRecall struct {
	IsNatureRecall bool
	Contents       []*ContentInfo
}

type ContentInfo struct {
	DocID          *content.DocIdentity
	SearchScore    float64
	DynamicTitleID string
	DynamicID      int64
}

type XSuger struct {
	IMEI       string
	OAID       string
	OAIDH      string
	IDFA       string
	AAID       string
	AndroidID  string
	MAC        string
	IDFV       string
	UDID       string
	Lng        string
	Lat        string
	LngLat     string
	LngLatTime string
	IdfaSrc    string
	CAID       string
	IPV4       string
}

type XAppZa struct {
	OS           string
	Release      string
	Model        string
	VersionName  string
	VersionCode  string
	Width        string
	Height       string
	Brand        string
	DeviceType   string
	Installer    string
	OperatorType string
	Product      string
}
