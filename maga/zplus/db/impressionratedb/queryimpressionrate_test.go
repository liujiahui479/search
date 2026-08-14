package impressionratedb

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/go/base/redis"
	"github.com/alicebob/miniredis"
)

func TestNewImpressionRateKV(t *testing.T) {
	ctx := context.Background()
	query := "蓝牙耳机"
	miniRedis, _ := miniredis.Run()
	pool, _ := newMockRedis(miniRedis)
	redisClient := redis.NewRWClient(pool)
	redisClient.Set(ctx, query, "100#1000", time.Hour)

	kv := NewImpressionRateKV(redisClient)
	rate, err := kv.Get(ctx, query)
	assert.Nil(t, err)
	assert.Equal(t, float64(1000*1000/100), rate)
}

func newMockRedis(mockRedis *miniredis.Miniredis) (redis.Pool, error) {
	addr := fmt.Sprintf("redis://%s", mockRedis.Addr())
	addr2, err := url.Parse(addr)
	if err != nil {
		return nil, err
	}
	opt := redis.Options{
		MasterAddr:   addr2,
		ReadTimeout:  time.Millisecond * time.Duration(1000),
		WriteTimeout: time.Millisecond * time.Duration(1000),
	}
	pool, err := redis.DiscoveryWithOptions("ad-babel-test4", &opt)
	return pool, err
}
