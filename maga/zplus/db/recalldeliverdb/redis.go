package recalldeliverdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	json "github.com/bytedance/sonic"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	metricRedisHit    = "maga.zplus.recall_deliver.redis.hit"
	metricRedisMiss   = "maga.zplus.recall_deliver.redis.miss"
	metricRedisFail   = "maga.zplus.recall_deliver.redis.fail"
	metricRedisReload = "maga.zplus.recall_deliver.redis.reload"
)

type RedisLoader struct {
	Rdb   redis.Client `inject:"redis"`
	cache *RecallDeliverCache

	getCreativeIDs func() []int64
}

func NewRedisLoader(cache *RecallDeliverCache, getCreativeIDs func() []int64) *RedisLoader {
	return &RedisLoader{
		cache:          cache,
		getCreativeIDs: getCreativeIDs,
	}
}

func (r *RedisLoader) redisKey(creativeID int64) string {
	return fmt.Sprintf(recallDeliverKey, creativeID)
}

func (r *RedisLoader) LoadOne(ctx context.Context, creativeID int64) *RecallDeliverData {
	res, err := r.Rdb.Get(ctx, r.redisKey(creativeID)).Result()
	if errors.Is(err, redis.Nil) {
		statsd.Increment(metricRedisMiss)
		return nil
	}
	if err != nil {
		statsd.Increment(metricRedisFail)
		return nil
	}
	if res == "" {
		return nil
	}
	d := &RecallDeliverData{}
	if err := json.Unmarshal([]byte(res), d); err != nil {
		statsd.Increment(metricRedisFail)
		return nil
	}
	statsd.Increment(metricRedisHit)
	return d
}

func (r *RedisLoader) ReloadAll(ctx context.Context) {
	statsd.Increment(metricRedisReload)
	ids := r.getCreativeIDs()
	log.Warnf(context.Background(), "[recalldeliverdb] ReloadAll ids=%d", len(ids))
	for _, cid := range ids {
		d := r.LoadOne(ctx, cid)
		if d == nil {
			continue
		}
		r.cache.Set(cid, d)
	}
}

func (r *RedisLoader) Start(ctx context.Context) {
	ticker := time.NewTicker(recallLevelUpdateTime * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.ReloadAll(ctx)
		}
	}
}
