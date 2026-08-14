package dropflowfilter

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"github.com/alicebob/miniredis"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/impressionratedb"
)

func TestFilter_Filter(t *testing.T) {
	ctx := context.Background()
	query := "蓝牙耳机"
	miniRedis, _ := miniredis.Run()
	pool, _ := newMockRedis(miniRedis)
	redisClient := redis.NewRWClient(pool)
	redisClient.Set(ctx, query, "100#1000", time.Hour)
	f := &FlowFilter{
		ImpRateKV:     impressionratedb.NewImpressionRateKV(redisClient),
		DropFlowRatio: 1000000,
	}
	reqCtx := model.NewFrameRequestContext()
	reqCtx.SetBizContext(&modelContext.Context{
		Pandora: &zplusContext.Context{
			Features: &zplusContext.FeatureSet{
				QueryInfo: &zplusContext.QueryInfo{
					Query: query,
				},
			},
		},
	})
	resp, err := f.Filter(ctx,
		reqCtx,
		nil, []*model.FrameItem{})
	assert.Len(t, resp, 0)
	assert.Nil(t, err)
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
