package commondb

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
)

const (
	defaultMGetPageSize   = 100
	negativeCacheSentinel = "__common_mget_redis_kv_nil__"
)

type CommonMgetRedisKv struct {
	Redis redis.Client `inject:"Redis"`
	Cache cache.Cache  `inject:"cache"`

	pageSize int
}

type mgetPage struct {
	keys []string
	cmd  *redis.SliceCmd
}

func (r *CommonMgetRedisKv) InitKV(config map[string]string) (any, error) {
	r.pageSize = defaultMGetPageSize
	if str, ok := config["pageSize"]; ok {
		if size, err := strconv.Atoi(str); err == nil && size > 0 {
			r.pageSize = size
		}
	}

	if r.Cache.Capacity > 0 {
		return cache.NewBatchCache[string, string](r.Cache, r)
	}
	return r, nil
}

func (r *CommonMgetRedisKv) Get(ctx context.Context, redisKeyList []string) (map[string]string, error) {
	if len(redisKeyList) == 0 {
		return make(map[string]string), nil
	}

	res := make(map[string]string, len(redisKeyList))
	pageSize := r.pageSize
	if pageSize <= 0 {
		pageSize = len(redisKeyList)
	}

	pages := make([]mgetPage, 0, (len(redisKeyList)+pageSize-1)/pageSize)
	pipe := r.Redis.Pipeline()

	for start := 0; start < len(redisKeyList); start += pageSize {
		end := start + pageSize
		if end > len(redisKeyList) {
			end = len(redisKeyList)
		}

		pageKeys := redisKeyList[start:end]
		pages = append(pages, mgetPage{
			keys: pageKeys,
			cmd:  pipe.MGet(ctx, pageKeys...),
		})
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}

	for _, page := range pages {
		vals, err := page.cmd.Result()
		if err != nil {
			return nil, err
		}

		for i, key := range page.keys {
			if i >= len(vals) {
				break
			}
			val, ok := vals[i].(string)
			if !ok {
				res[key] = negativeCacheSentinel
				continue
			}
			res[key] = val
		}
	}

	return res, nil
}

func IsNegativeCacheValue(value string) bool {
	return value == negativeCacheSentinel
}

func (r *CommonMgetRedisKv) Set(ctx context.Context, kvs map[string]string) error {
	return fmt.Errorf("CommonMgetRedisKv Set is not supported")
}

func (r *CommonMgetRedisKv) Del(ctx context.Context, redisKeyList []string) error {
	return fmt.Errorf("CommonMgetRedisKv Del is not supported")
}
