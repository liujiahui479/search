package mau

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	retryTimes = 3
)

type RedisData struct {
	client redis.Client
}

func NewRedisData(client redis.Client) *RedisData {
	return &RedisData{
		client: client,
	}
}

func (rd *RedisData) GetMemberID(ctx context.Context, timestamp time.Time) string {
	key := fmt.Sprintf("ad-effect:unixtime_member:%d", timestamp.Unix())

	var id string
	var e error
	for i := 0; i < retryTimes; i++ {
		id, e = rd.client.SPop(ctx, key).Result()
		if e == nil || errors.Is(e, redis.Nil) {
			break
		} else {
			statsd.Increment(fmt.Sprintf(mauErrorBucket, "member_redis"))
			log.Errorf(ctx, "mau: get member id %s error %s", key, e.Error())
			time.Sleep(time.Duration(i+1) * 10 * time.Millisecond)
		}
	}

	return id
}

func (rd *RedisData) GetMemberRequest(ctx context.Context, id string) []byte {
	key := fmt.Sprintf("ad-effect:member:%s", id)
	bytes, e := rd.client.Get(ctx, key).Bytes()
	if e != nil && !errors.Is(e, redis.Nil) {
		statsd.Increment(fmt.Sprintf(mauErrorBucket, "request_redis"))
		log.Errorf(ctx, "mau: get member request %s error %s", key, e.Error())
	}
	return bytes
}
