package zplusblackuser

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type BlacklistKV struct {
	RedisClient redis.Client `inject:"redis"`
	data        map[int64]bool
}

func (b *BlacklistKV) InitKV(_ map[string]string) (any, error) {
	b.data = b.load()
	if len(b.data) == 0 {
		return nil, fmt.Errorf("zplus black list cache update len is 0")
	}
	go b.asyncLoad()
	return b, nil
}

func (b *BlacklistKV) asyncLoad() {
	for {
		time.Sleep(10 * time.Minute)
		ctx := context.Background()
		result := b.load()
		if len(result) > 0 {
			b.data = result
		} else {
			log.Error(ctx, "load zplus black list len is 0")
		}
	}

}

func (b *BlacklistKV) Get(key int64) bool {
	return b.data[key]
}

func (b *BlacklistKV) sync(key string) ([]int64, bool) {
	ctx := context.Background()
	var cursor uint64 = 0
	ids := make([]int64, 0, 50000)

	for {
		var keys []string
		var e error
		keys, cursor, e = b.RedisClient.SScan(ctx, key, cursor, "", 1000).Result()
		if e != nil {
			log.Errorf(ctx, "update blacklist cache error: %s", e.Error())
			break
		}

		for _, k := range keys {
			if id, err := strconv.ParseInt(k, 10, 64); err == nil {
				ids = append(ids, id)
			}
		}

		if cursor == 0 {
			break
		}
	}
	statsd.Gauge(fmt.Sprintf("ad-assigner.zplus.cache.blacklist"), float64(len(ids)))
	return ids, true
}

func (b *BlacklistKV) load() map[int64]bool {
	users := make([]int64, 0, 50000)
	ps, _ := b.sync("pu:users")
	blackListUsers, _ := b.sync("black:list:users")
	users = append(users, ps...)
	users = append(users, blackListUsers...)
	if len(users) == 0 {
		return nil
	}
	res := make(map[int64]bool, len(users))
	for _, r := range users {
		res[r] = true
	}
	return res
}
