package context

import (
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

func TestAppendAdxRequestLogKeepsMultipleLogsForSameDeal(t *testing.T) {
	s := NewSafeRequestLog()

	s.AppendAdxRequestLog(1, false, &KafkaLog{
		Topic: TopicAdAdxLog,
		LogStruct: map[string]string{
			"action_type":        "request",
			"deal_id":            "1",
			"is_cache_creative":  "0",
			"request_log_marker": "realtime",
		},
	})
	s.AppendAdxRequestLog(1, true, &KafkaLog{
		Topic: TopicAdAdxLog,
		LogStruct: map[string]string{
			"action_type":        "request",
			"deal_id":            "1",
			"is_cache_creative":  "1",
			"request_log_marker": "cache",
		},
	})

	if got := len(s.KafkaAdxRequestLogs); got != 2 {
		t.Fatalf("KafkaAdxRequestLogs len = %d, want 2", got)
	}

	var first, second map[string]string
	if err := json.Unmarshal(s.KafkaAdxRequestLogs[0].LogMsg, &first); err != nil {
		t.Fatalf("unmarshal first log: %v", err)
	}
	if err := json.Unmarshal(s.KafkaAdxRequestLogs[1].LogMsg, &second); err != nil {
		t.Fatalf("unmarshal second log: %v", err)
	}
	if first["request_log_marker"] != "realtime" || second["request_log_marker"] != "cache" {
		t.Fatalf("request logs were overwritten: first=%v second=%v", first, second)
	}
}

func TestSetAdxRequestLogReasonUpdatesMatchingDealAndCacheFlagOnly(t *testing.T) {
	s := NewSafeRequestLog()

	s.AppendAdxRequestLog(1, false, &KafkaLog{
		Topic: TopicAdAdxLog,
		LogStruct: map[string]string{
			"action_type":       "request",
			"deal_id":           "1",
			"is_cache_creative": "0",
		},
	})
	s.AppendAdxRequestLog(1, true, &KafkaLog{
		Topic: TopicAdAdxLog,
		LogStruct: map[string]string{
			"action_type":       "request",
			"deal_id":           "1",
			"is_cache_creative": "1",
		},
	})
	s.AppendAdxRequestLog(2, false, &KafkaLog{
		Topic: TopicAdAdxLog,
		LogStruct: map[string]string{
			"action_type":       "request",
			"deal_id":           "2",
			"is_cache_creative": "0",
		},
	})

	s.SetAdxRequestLogReason("third_bid_loss_cache", 1, false)

	var first, second, third map[string]string
	if err := json.Unmarshal(s.KafkaAdxRequestLogs[0].LogMsg, &first); err != nil {
		t.Fatalf("unmarshal first log: %v", err)
	}
	if err := json.Unmarshal(s.KafkaAdxRequestLogs[1].LogMsg, &second); err != nil {
		t.Fatalf("unmarshal second log: %v", err)
	}
	if err := json.Unmarshal(s.KafkaAdxRequestLogs[2].LogMsg, &third); err != nil {
		t.Fatalf("unmarshal third log: %v", err)
	}
	if first["inner_tag"] != "third_bid_loss_cache" {
		t.Fatalf("matching log inner_tag = %q, want %q", first["inner_tag"], "third_bid_loss_cache")
	}
	if second["inner_tag"] != "" {
		t.Fatalf("same-deal cache log inner_tag = %q, want empty", second["inner_tag"])
	}
	if third["inner_tag"] != "" {
		t.Fatalf("non-matching deal log inner_tag = %q, want empty", third["inner_tag"])
	}
}
