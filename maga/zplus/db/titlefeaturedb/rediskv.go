package titlefeaturedb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"
	"github.com/duke-git/lancet/v2/cryptor"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type redisKv struct {
	rdb redis.Client
}

func NewRedisKv(rdb redis.Client) (*redisKv, error) {
	s := &redisKv{rdb: rdb}
	return s, nil
}

func (d *redisKv) Get(ctx context.Context, title string) (*Feature, error) {
	emb := make([]float64, 0)
	titleMD5 := cryptor.Md5String(title)
	embKey := fmt.Sprintf(searchDtEmdRedisKey, titleMD5)
	segmentKey := fmt.Sprintf(searchDtSegmentRedisKey, titleMD5)

	data, err := d.rdb.Get(ctx, embKey).Bytes()
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(data, &emb); err != nil {
		return nil, err
	}

	SegBytes, err := d.rdb.Get(ctx, segmentKey).Bytes()
	if err != nil {
		return nil, err
	}

	return &Feature{Segment: SegBytes, Embedding: emb}, nil
}

func (d *redisKv) Set(ctx context.Context, k string, v *Feature) error {
	return nil
}

func (d *redisKv) Del(ctx context.Context, k string) error {
	return nil
}

const (
	searchDtEmdRedisKey     = "content_deliver_index.dt.%s.embedding"
	searchDtSegmentRedisKey = "content_deliver_index.dt.%s.segment"
)
