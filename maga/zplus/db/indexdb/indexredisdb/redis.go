package indexredisdb

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"

	"git.in.zhihu.com/go/base/redis"
)

const (
	redisKeyProcessCp    = "zplus:index:processing:cp"
	redisKeyCreativeInfo = "zplus:index:cp:%v"
)

const (
	pageSize       = 100
	scanCount      = 1000
	initContentCnt = 50000
	retryNum       = 3
	mgetWorkers    = 4
)

type creativeKey struct {
	id  int64
	key string
}

type RedisKV struct {
	Redis redis.Client `inject:"Redis"`

	retryNum int
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{
		Redis:    redis,
		retryNum: retryNum,
	}
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func (r *RedisKV) GetCP(ctx context.Context, creativeID int64) (string, error) {
	return r.Redis.Get(ctx, fmt.Sprintf(redisKeyCreativeInfo, creativeID)).Result()
}

func (r *RedisKV) GetProcessCreativeIDs(ctx context.Context) ([]string, error) {
	creativeIDs := make([]string, 0, initContentCnt)
	var cursor uint64
	for {
		result, newCursor, err := r.doSScanWithRetry(ctx, redisKeyProcessCp, cursor, "", scanCount)
		if err != nil {
			return nil, err
		}

		creativeIDs = append(creativeIDs, result...)

		if newCursor == 0 {
			break
		}

		cursor = newCursor
	}

	log.Warnf(ctx, "redis getProcessCreativeIDs len:%d", len(creativeIDs))
	return creativeIDs, nil
}

func (r *RedisKV) doSScanWithRetry(ctx context.Context, key string, cursor uint64, match string, scanCount int64) (result []string, newCursor uint64, err error) {
	for i := 0; i < r.retryNum; i++ {
		result, newCursor, err = r.Redis.SScan(ctx, key, cursor, match, scanCount).Result()
		if err == nil {
			break
		}
		if !r.sleepBeforeRetry(ctx, i) {
			return result, newCursor, ctx.Err()
		}
	}

	return
}

func (r *RedisKV) Load(ctx context.Context) (map[int64]string, error) {
	creativeIDs, err := r.GetProcessCreativeIDs(ctx)
	if err != nil {
		return nil, err
	}
	if len(creativeIDs) == 0 {
		return map[int64]string{}, nil
	}

	result := make(map[int64]string, len(creativeIDs))
	pages := slices.Paginate(creativeIDs, pageSize)

	workerNum := mgetWorkers
	if len(pages) < workerNum {
		workerNum = len(pages)
	}

	pageCh := make(chan []string, len(pages))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < workerNum; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for subIDs := range pageCh {
				if ctx.Err() != nil {
					return
				}
				subVals, err := r.getValsByCreativeIDs(ctx, subIDs)
				if err != nil {
					log.Errorf(ctx, "redis getValsByCreativeIDs err: %+v", err)
					continue
				}

				mu.Lock()
				for creativeID, msg := range subVals {
					result[creativeID] = msg
				}
				mu.Unlock()
			}
		}()
	}

	for _, page := range pages {
		pageCh <- page
	}
	close(pageCh)
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	log.Warnf(ctx, "redis result len:%d", len(result))
	hostname, _ := os.Hostname()
	statsd.Gauge(fmt.Sprintf("zplus.index.redis.%v.load", hostname), float64(len(result)))
	return result, nil
}

func (r *RedisKV) getValsByCreativeIDs(ctx context.Context, creativeIDs []string) (map[int64]string, error) {
	entries := make([]creativeKey, 0, len(creativeIDs))
	keys := make([]string, 0, len(creativeIDs))
	for _, creativeIDStr := range creativeIDs {
		creativeID, err := strconv.ParseInt(creativeIDStr, 10, 64)
		if err != nil {
			log.Errorf(ctx, "invalid creative id: %s, err: %+v", creativeIDStr, err)
			continue
		}
		key := fmt.Sprintf(redisKeyCreativeInfo, creativeID)
		entries = append(entries, creativeKey{id: creativeID, key: key})
		keys = append(keys, key)
	}

	if len(keys) == 0 {
		return map[int64]string{}, nil
	}

	msgs, err := r.doMGetWithRetry(ctx, keys)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return map[int64]string{}, nil
		}
		return nil, err
	}

	result := make(map[int64]string, len(keys))
	for i, entry := range entries {
		val := msgs[i]
		if val == nil {
			continue
		}

		msg, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("invalid data type: %T", val)
		}

		result[entry.id] = msg
	}

	return result, nil
}

func (r *RedisKV) doMGetWithRetry(ctx context.Context, keys []string) (msgs []interface{}, err error) {
	for i := 0; i < r.retryNum; i++ {
		msgs, err = r.Redis.MGet(ctx, keys...).Result()
		if err == nil {
			break
		}
		if !r.sleepBeforeRetry(ctx, i) {
			return msgs, ctx.Err()
		}
	}
	return
}

func (r *RedisKV) sleepBeforeRetry(ctx context.Context, attempt int) bool {
	if attempt >= r.retryNum-1 {
		return true
	}

	timer := time.NewTimer(10 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
