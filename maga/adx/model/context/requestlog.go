package context

import (
	"sync"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	TopicAdAdxLog          = "data.plutus-adreaper.ad-adx-log"
	TopicAdEngine          = "data.ad-engine.ad"
	TopicAdAssignerBid     = "data.ad-assigner.bid"
	TopicAdAssignerRealReq = "data.ad-assigner.real-req"
)

type KafkaLog struct {
	Topic     string
	LogStruct interface{}
	LogMsg    []byte
	DealID    int64
	IsCache   bool
}

type SafeDeliverInfo struct {
	DeliverTracks []string

	KafkaAdxRequestLogs []*KafkaLog
	KafkaAdxLogs        []*KafkaLog
	KafkaAdEngineLogs   []*KafkaLog
	KafkaAdBidLogs      []*KafkaLog
	KafkaAdRealReqLogs  []*KafkaLog
	mu                  sync.Mutex
}

func NewSafeRequestLog() *SafeDeliverInfo {
	return &SafeDeliverInfo{
		KafkaAdxLogs:        make([]*KafkaLog, 0),
		KafkaAdEngineLogs:   make([]*KafkaLog, 0),
		KafkaAdBidLogs:      make([]*KafkaLog, 0),
		KafkaAdRealReqLogs:  make([]*KafkaLog, 0),
		DeliverTracks:       make([]string, 0),
		KafkaAdxRequestLogs: make([]*KafkaLog, 0),
	}
}

func (s *SafeDeliverInfo) SetAdxRequestLogReason(reason string, dealID int64, isCache bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, val := range s.KafkaAdxRequestLogs {
		if val == nil || val.DealID != dealID || val.IsCache != isCache || len(val.LogMsg) == 0 {
			continue
		}
		var mapKey map[string]string
		_ = json.Unmarshal(val.LogMsg, &mapKey)
		if len(mapKey) == 0 || mapKey["action_type"] != "request" {
			continue
		}
		mapKey["inner_tag"] = reason
		val.LogMsg, _ = json.Marshal(mapKey)
	}
}

func (s *SafeDeliverInfo) AppendKafkaLog(val *KafkaLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val.LogMsg, _ = json.Marshal(val.LogStruct)
	switch val.Topic {
	case TopicAdEngine:
		s.KafkaAdEngineLogs = append(s.KafkaAdEngineLogs, val)
	case TopicAdAdxLog:
		s.KafkaAdxLogs = append(s.KafkaAdxLogs, val)
	case TopicAdAssignerBid:
		s.KafkaAdBidLogs = append(s.KafkaAdBidLogs, val)
	case TopicAdAssignerRealReq:
		s.KafkaAdRealReqLogs = append(s.KafkaAdRealReqLogs, val)
	}
}

func (s *SafeDeliverInfo) AppendAdxRequestLog(dealID int64, isCache bool, val *KafkaLog) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val.DealID = dealID
	val.IsCache = isCache
	val.LogMsg, _ = json.Marshal(val.LogStruct)
	s.KafkaAdxRequestLogs = append(s.KafkaAdxRequestLogs, val)
}

func (s *SafeDeliverInfo) AppendDeliverURL(deliver []string) {
	s.DeliverTracks = append(s.DeliverTracks, deliver...)
}
