package zplussearchitemdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
	feature "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RedisBatchKV struct {
	Redis     redis.Client `inject:"Redis"`
	CacheConf cache.Cache  `inject:"cache"`
}

func NewRedisBatchKV(redis redis.Client) *RedisBatchKV {
	return &RedisBatchKV{
		Redis: redis,
	}
}

func (kv *RedisBatchKV) InitKV(config map[string]string) (any, error) {
	if kv.CacheConf.Capacity <= 0 {
		return nil, fmt.Errorf("zplussearchitemdb redis cache capacity id %d", kv.CacheConf.Capacity)
	}
	return cache.NewBatchCache(kv.CacheConf, kv)
}

func (kv *RedisBatchKV) Get(ctx context.Context, ids []model.FrameUniqueID) (map[model.FrameUniqueID]*feature.ZplusSearchItem, error) {
	if len(ids) == 0 {
		return make(map[model.FrameUniqueID]*feature.ZplusSearchItem), nil
	}

	keys := make([]string, 0, len(ids))
	for _, id := range ids {
		keys = append(keys, redisKey(id))
	}

	vals, err := kv.Redis.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	if len(vals) != len(keys) {
		return nil, errors.New("vals len not eq keys len")
	}

	resp := make(map[model.FrameUniqueID]*feature.ZplusSearchItem, len(ids))
	for k, id := range ids {
		val, ok := vals[k].(string)
		if !ok {
			continue
		}

		var item feature.ZplusSearchItem
		if err := proto.Unmarshal(byteconv.StringToBytes(val), &item); err == nil {
			resp[id] = &item
		}
	}
	return resp, nil
}

func (kv *RedisBatchKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]*feature.ZplusSearchItem) error {
	return nil
}

func (kv *RedisBatchKV) Del(ctx context.Context, k []model.FrameUniqueID) error {
	return nil
}

func redisKey(k model.FrameUniqueID) string {

	docType := "0"
	switch k.DocType {
	case content.DocType_Answer:
		docType = "2"
	case content.DocType_Article:
		docType = "3"
	}
	return strings.Join([]string{"search-content-fe", docType, strconv.FormatInt(k.Id, 10)}, ":")
}
