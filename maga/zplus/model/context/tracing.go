package context

import (
	"context"
)

type Tracing struct {
	RequestID    string            `json:"request_id"`
	AdZoneID     string            `json:"ad_zone_id"`
	Platform     string            `json:"platform"`
	LoginUserID  string            `json:"login_user_id"`
	TopicCount   string            `json:"topic_count"`
	Recall       string            `json:"recall"`
	RecallDetail map[string]int64  `json:"recall_detail"`
	FilterInfo   map[string]string `json:"filter_info,omitempty"`
	BidQueueLen  string            `json:"bid_queue_len,omitempty"`
	Timestamp    string            `json:"time_stamp"`
	UseTime      string            `json:"use_time"`
}

type tracingContextKey struct{}

func NewTracingContext(ctx context.Context, c *Tracing) context.Context {
	return context.WithValue(ctx, tracingContextKey{}, c)
}

func TracingFromContext(ctx context.Context) (*Tracing, bool) {
	c, ok := ctx.Value(tracingContextKey{}).(*Tracing)
	return c, ok
}

type RayTracing struct {
	Total        int                 `json:"total"`
	RequestID    string              `json:"request_id"`
	LoginUserID  string              `json:"login_user_id"`
	AdZoneID     string              `json:"ad_zone_id"`
	Timestamp    string              `json:"time_stamp"`
	DeliverList  []string            `json:"deliver_list"`
	FilteredList map[string][]string `json:"filtered_list"`
	ZaRequestID  string              `json:"za_request_id"`
	Topics       []string            `json:"topics"`
	Interests    []string            `json:"interests"`
	SearchQuery  string              `json:"query"`
}

type rayTracingContextKey struct{}

func NewRayTracingContext(ctx context.Context, c *RayTracing) context.Context {
	return context.WithValue(ctx, rayTracingContextKey{}, c)
}

func RayTracingFromContext(ctx context.Context) (*RayTracing, bool) {
	c, ok := ctx.Value(rayTracingContextKey{}).(*RayTracing)
	return c, ok
}
