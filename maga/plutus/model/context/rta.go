package context

import (
	"context"

	rta_proto "git.in.zhihu.com/ad-engine/tower/maga/gen-go/rta"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	ResponseCodeNone = 0
	ResponseCodeAll  = 1
	ResponseCodePart = 2
)

const (
	ResponseCodeTimeout    = 3
	ResponseCodeOtherError = -1
	ResponseCodeRand       = -2
)

const MaxBidWeight = 100

const NotBidTimeKey = "nbt"

type BidStrategy struct {
	BidWeight float64 `json:"bid_weight"`
}

type TokenItem struct {
	Info          *rtadb.RTAInfo
	UserCampaigns map[int64]map[int64]*BidStrategy
	Strategys     map[int64]struct{}
	DPAAds        []*model.FrameItem
}

type RtaResult struct {
	TokenItem    *TokenItem
	Res          *rta_proto.Response
	Code         int64
	BidCampaigns map[int64]map[int64]*BidStrategy
	BidStrategys map[int64]struct{}
}

func (r *RtaResult) Invalid() bool {
	return r.Code == ResponseCodeOtherError || r.Code == ResponseCodeTimeout
}

type RTAFrequency struct {
	Data map[string]map[string]int64
}

func NewRTAFrequency(ctx context.Context, bytes []byte) *RTAFrequency {
	freq := &RTAFrequency{
		Data: make(map[string]map[string]int64),
	}
	if len(bytes) == 0 {
		return freq
	}
	if e := json.Unmarshal(bytes, &freq.Data); e != nil {
		log.Errorf(ctx, "rta: parse redis data[%s]%s", string(bytes), e.Error())
		return nil
	}
	return freq
}

func (freq *RTAFrequency) TokenNotBidTime(token string) int64 {
	return freq.Data[token][NotBidTimeKey]
}

func (freq *RTAFrequency) HourTimes(token string, hour string) int64 {
	return freq.Data[token][hour]
}

func (freq *RTAFrequency) SetTokenData(token string, hour string, cacheTime int64) {
	info := make(map[string]int64)
	if hour != "" {
		info[hour] = freq.HourTimes(token, hour) + 1
	}
	if cacheTime > 0 {
		info[NotBidTimeKey] = cacheTime
	}
	if len(info) > 0 {
		freq.Data[token] = info
	} else {
		delete(freq.Data, token)
	}
}

func (freq *RTAFrequency) ToRedisValue() string {
	if len(freq.Data) == 0 {
		return ""
	}
	bytes, _ := json.Marshal(freq.Data)
	return string(bytes)
}
