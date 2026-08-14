package model

import (
	"crypto/md5"
	"encoding/base64"
	"net/url"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/google/go-querystring/query"
)

type DeliverLogInfo struct {
	Index                    int
	Ark                      int
	SessionID                string
	OcpxType                 int
	OcpcConversionPrice      float64
	OcpxGoal                 int
	DynamicTitleID           string
	DynamicTitleSource       int
	DynamicTitlePluginCtr    float64
	CostType                 int
	HasDynamicTitle          string
	RelInfo                  string
	WildcardTitleSelectWords string
	RelationScore            float64
	IsPlantTree              int
	Exp                      string
	KeywordID                string
	KeywordMatchType         string
	DeliverInfo              string `json:"deliver_info"`
	BreakTime                int
	IntelligentTarget        string
}

type TrackURLQueryInfo struct {
	ED                     *EncryptParam `url:"-"`
	UserIP                 string        `url:"ui"`
	Area                   string        `url:"cc"`
	LiveArea               string        `url:"cl"`
	RequestID              string        `url:"ri"`
	Index                  int           `url:"-"`
	DeliverStartTime       int64         `url:"dts"`
	Ctr                    float64       `url:"ar"`
	ContentLevel           string        `url:"cla"`
	ImageStryle            string        `url:"isy"`
	ZK                     string        `url:"zk"`
	OcpxCtr                float64       `url:"octr"`
	BudgetFactorValue      float64       `url:"obf"`
	AlgorithmWeight        float64       `url:"currency"`
	WeightCoef             float64       `url:"-"`
	ZaRequestID            string        `url:"zri"`
	Platform               string        `url:"pt"`
	ClientVersion          string        `url:"cv"`
	MixInfo                string        `url:"mix"`
	SearchWordIndustry     string        `url:"swi"`
	DynamicTitlePluginCtr  float64       `url:"-"`
	SelectDynamicTitleType int           `url:"-"`
	RelationScore          float64       `url:"tev"`
	IsPlantTree            int           `url:"-"`
	Exp                    string        `url:"exp"`
}

func (tri *TrackURLQueryInfo) ToURLString() string {
	values, _ := query.Values(tri)
	valueEncode := values.Encode()

	us, err := url.QueryUnescape(valueEncode)
	if err != nil {
		return valueEncode
	}
	return us
}

const (
	edXorCrcLen = 8
)

type EncryptParam struct {
	ContentType              string  `url:"cty"`
	ContentID                string  `url:"ci"`
	Ark                      int     `url:"ark"`
	MemberID                 int64   `url:"lui"`
	SessionID                string  `url:"si"`
	AdZoneID                 int64   `url:"azi"`
	AdvertiserID             int64   `url:"avi"`
	AdID                     int64   `url:"ai"`
	CampID                   string  `url:"cai"`
	CreativeID               int64   `url:"cri"`
	CostType                 int8    `url:"cot"`
	Cost                     float64 `url:"cos"`
	BidPrice                 float64 `url:"bp"`
	CtID                     string  `url:"ct"`
	Source                   int8    `url:"so"`
	ContentGroupID           int64   `url:"cgi"`
	UID                      int64   `url:"pri"`
	UserIndustryID           int64   `url:"uin"`
	IsCost                   string  `url:"ic"`
	OcpxType                 int8    `url:"ocpxs"`
	OcpxPrice                string  `url:"ocpxp"`
	ContentAttachUID         int64   `url:"pri2"`
	ProductID                int64   `url:"rpri"`
	ClusterID                string  `url:"cls"`
	SimHashID                int64   `url:"sim"`
	TrafficSource            int8    `url:"tso"`
	DynamicTitleID           string  `url:"cdti"`
	DynamicTitleSource       int8    `url:"cdtt"`
	HasDynamicTitle          string  `url:"cdts"`
	OcpxGoal                 int64   `url:"ocpxgoal"`
	PluginHasCallback        int     `url:"phc"`
	OcpxCvr                  string  `url:"ocvr"`
	DeepCvr                  string  `url:"dcvr"`
	BootID                   string  `url:"bootid"`
	KeywordID                string  `url:"kwid"`
	KeywordMatchType         string  `url:"kwt"`
	SearchWord               string  `url:"sw"`
	CheckBudget              int     `url:"chb"`
	IsGoods                  int     `url:"igs"`
	ContentPluginRelation    string  `url:"cpr"`
	EcpcStatus               int8    `url:"ecpcs"`
	ZPlusProductType         int     `url:"zpluspt"`
	AdBidPrice               float64 `url:"abp"`
	PredictBidPrice          float64 `url:"prebp"`
	AlgFactor                string  `url:"afac"`
	MatchCrowds              string  `url:"cpi"`
	RelInfo                  string  `url:"relinfo"`
	ContentTarget            string  `url:"ctt"`
	WildcardTitleSelectWords string  `url:"wpws"`
	ServiceProvider          string  `url:"sp"`
}

func (ed *EncryptParam) Encrypt() string {
	urlValues, _ := query.Values(ed)
	strEd := urlValues.Encode()
	en, err := ed.xorEncrypt([]byte(strEd), []byte("kE9J8CZ@N%Rg1PL0"), edXorCrcLen)
	if err != nil {
		statsd.Increment("maga:ed:handler:fail")
	}
	return base64.URLEncoding.EncodeToString(en)
}

func (ed *EncryptParam) xorEncrypt(origData []byte, pubkey []byte, crcLen int) ([]byte, error) {
	elen := len(pubkey)
	result := make([]byte, len(origData))

	for i, obyte := range origData {
		ebyte := pubkey[i%elen]
		result[i] = obyte ^ ebyte
	}

	sign := md5.New()
	if _, err := sign.Write(origData); err != nil {
		return nil, err
	}
	signmd5 := sign.Sum(nil)[0:crcLen]

	result = append(result, signmd5...)

	return result, nil
}
