package logdb

import (
	"context"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/gogo/protobuf/proto"
)

type logKV struct {
	rdb redis.Client

	expire time.Duration
}

func (r *logKV) Get(ctx context.Context, k Key) (*feature.FeatureSet, error) {
	return &feature.FeatureSet{}, nil
}

func (r *logKV) Set(ctx context.Context, k Key, v *feature.FeatureSet) error {
	bytes, err := proto.Marshal(v)
	if err != nil {
		return err
	}
	redisKey := k.RequestID
	r.rdb.Set(ctx, redisKey, bytes, r.expire)
	return nil
}

func (r *logKV) Del(ctx context.Context, k Key) error {
	return nil
}

func NewLogKV(rdb redis.Client, expire time.Duration) *logKV {
	return &logKV{
		rdb:    rdb,
		expire: expire,
	}
}
