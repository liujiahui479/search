package impressionratedb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
)

const (
	impRateLen = 2
)

type impressionRateKV struct {
	redis redis.Client
}

func NewImpressionRateKV(redis redis.Client) *impressionRateKV {
	return &impressionRateKV{redis: redis}
}

func (kv *impressionRateKV) Get(ctx context.Context, query string) (float64, error) {

	val, err := kv.redis.Get(ctx, query).Result()
	if kv.checkRedisErr(err) != nil {
		return 0, err
	}

	return kv.parseQueryImpRate(val)
}

func (kv *impressionRateKV) Set(ctx context.Context, query string, v float64) error {

	panic("implement me")
}

func (kv *impressionRateKV) Del(ctx context.Context, query string) error {

	panic("implement me")
}

func (kv *impressionRateKV) parseQueryImpRate(redisResp string) (float64, error) {
	vals := strings.Split(redisResp, "#")
	if len(vals) != impRateLen {
		return 0, nil
	}

	request, err := strconv.ParseInt(vals[0], 10, 64)
	if err != nil {
		return 0, err
	}

	impression, err := strconv.ParseInt(vals[1], 10, 64)
	if err != nil {
		return 0, err
	}

	if request <= 0 {
		return 0, nil
	}

	return float64(impression) * 1000 / float64(request), nil
}

func (kv *impressionRateKV) checkRedisErr(err error) error {
	if err == nil || errors.Is(err, redis.Nil) {
		return nil
	}

	return err
}
