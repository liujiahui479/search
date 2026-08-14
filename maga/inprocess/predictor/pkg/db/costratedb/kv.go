package costratedb

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"github.com/gogo/protobuf/proto"
)

type constRateKV struct {
	rdb redis.Client
}

func (c *constRateKV) Get(ctx context.Context, keyList []string) (map[string]float64, error) {
	values, err := c.rdb.MGet(ctx, keyList...).Result()
	result := make(map[string]float64, len(values))
	for index, v := range values {
		switch data := v.(type) {
		case string:
			convMeta := &ad.ConvMeta{}
			err = proto.Unmarshal([]byte(data), convMeta)
			if err != nil {
				log.Errorf(ctx, "unmarshal conv meta failed %v", err)
				continue
			}
			if convMeta.CostRate != nil {
				result[keyList[index]] = *convMeta.CostRate
			}
		}
	}
	return result, nil
}

func (c *constRateKV) Set(ctx context.Context, kvs map[string]float64) error {
	return nil
}

func (c *constRateKV) Del(ctx context.Context, keys []string) error {
	return nil
}

func NewConstRateKV(rdb redis.Client) *constRateKV {
	return &constRateKV{
		rdb: rdb,
	}
}
