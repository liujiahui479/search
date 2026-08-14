package creativemergedb

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"github.com/gogo/protobuf/proto"
)

type creativeMergeKV struct {
	redisClient redis.Client
}

func NewCreativeMergeKV(rdb redis.Client) *creativeMergeKV {
	return &creativeMergeKV{redisClient: rdb}
}

func (r *creativeMergeKV) Set(ctx context.Context, kvs map[string]*ad.CreativeInfo) error {
	return nil
}

func (r *creativeMergeKV) Del(ctx context.Context, keys []string) error {
	return nil
}

func (r *creativeMergeKV) Get(ctx context.Context, key []string) (map[string]*ad.CreativeInfo, error) {
	values, err := r.redisClient.MGet(ctx, key...).Result()
	if err != nil {
		return nil, err
	}
	result := make(map[string]*ad.CreativeInfo, len(values))
	for index, v := range values {
		switch data := v.(type) {
		case string:
			creativeInfo := &ad.CreativeInfo{}
			err = proto.Unmarshal([]byte(data), creativeInfo)
			if err != nil {
				log.Errorf(ctx, "unmarshal creative info failed %v", err)
				continue
			}
			result[key[index]] = creativeInfo
		}
	}
	return result, nil
}
