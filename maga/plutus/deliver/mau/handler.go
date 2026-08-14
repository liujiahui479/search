package mau

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
)

type Handler struct {
	timestamp  time.Time
	days       int
	redisData  *RedisData
	extraHours int
}

func NewHandler(timestamp time.Time, redisClient redis.Client) *Handler {
	return &Handler{
		timestamp:  timestamp,
		days:       config.GetInt("mau_days", 8),
		extraHours: config.GetInt("mau_extra_hours", 0),
		redisData:  NewRedisData(redisClient),
	}
}

func (m *Handler) Request() []*assigner_engine_thrift.Request {
	reqs := make([]*assigner_engine_thrift.Request, 0, m.days)
	for i := 0; i < m.days; i++ {
		if m.extraHours > 0 {
			for j := 0; m.timestamp.Hour()+(j+1)*m.extraHours < 24; j++ {
				timeReq := m.getTimeRequest(m.timestamp.AddDate(0, 0, -(i+1)*7).Add(time.Hour * time.Duration(j+1)))
				if len(timeReq) == 0 {
					continue
				}
				reqs = append(reqs, timeReq...)
			}
		}
		timeReq := m.getTimeRequest(m.timestamp.AddDate(0, 0, -(i+1)*7))
		if len(timeReq) == 0 {
			continue
		}
		reqs = append(reqs, timeReq...)

	}
	return reqs
}

func (m *Handler) getTimeRequest(timestamp time.Time) []*assigner_engine_thrift.Request {
	ctx := context.Background()
	reqs := make([]*assigner_engine_thrift.Request, 0, 8)
	for {
		memberID := m.redisData.GetMemberID(ctx, timestamp)
		if memberID == "" {
			break
		}
		statsd.Increment(fmt.Sprintf(mauErrorBucket, "member"))
		if req := m.getUserRequest(ctx, memberID); req != nil {
			reqs = append(reqs, req)
		}
	}
	return reqs
}

func (m *Handler) getUserRequest(ctx context.Context, memberID string) *assigner_engine_thrift.Request {
	bytes := m.redisData.GetMemberRequest(ctx, memberID)
	if len(bytes) == 0 {
		return nil
	}
	return NewRedisRequest().ToAssignerRequest(ctx, memberID, bytes)
}
