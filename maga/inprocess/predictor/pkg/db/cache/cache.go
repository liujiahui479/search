package cache

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/ottercache"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/random"
	"github.com/maypok86/otter"
	"golang.org/x/time/rate"
)

type message[K comparable] struct {
	keys []K
}

type cacheBatchKV[K comparable, V any] struct {
	cache *otter.CacheWithVariableTTL[K, V]

	source db.BatchKV[K, V]

	taskChannel chan message[K]

	taskTimeOut time.Duration

	taskCapacity int64

	limiter *rate.Limiter

	name string

	TTl time.Duration

	ProcessPageSize int
}

func NewAsyncBatch[K comparable, V any](
	name string,
	opt option.Cache,
	source db.BatchKV[K, V],
) *cacheBatchKV[K, V] {
	otterCache := ottercache.NewOtterCache[K, V](opt)
	res := &cacheBatchKV[K, V]{
		cache:           otterCache,
		source:          source,
		taskChannel:     make(chan message[K], opt.TaskCapacity),
		taskCapacity:    opt.TaskCapacity,
		taskTimeOut:     opt.TaskTimeOut,
		limiter:         rate.NewLimiter(rate.Limit(opt.SrcLimitBySec), 4),
		name:            name,
		TTl:             opt.TTL,
		ProcessPageSize: int(opt.ProcessPageSize),
	}
	go res.consumeTask()
	return res
}

func (c *cacheBatchKV[K, V]) Get(ctx context.Context, keys []K) (map[K]V, error) {

	if len(keys) == 0 {
		return map[K]V{}, nil
	}
	result := make(map[K]V, len(keys))

	var misses []K
	var hitCount int = 0
	for _, key := range keys {
		v, ok := c.cache.Get(key)
		if !ok {
			misses = append(misses, key)
			continue
		}
		result[key] = v
		hitCount++
	}
	statsd.TimeInMilliseconds("plutus-predictor.cache."+c.name+".miss", float64(len(misses)))
	statsd.TimeInMilliseconds("plutus-predictor.cache."+c.name+".get", float64(len(keys)))
	statsd.TimeInMilliseconds("plutus-predictor.cache."+c.name+".hit", float64(hitCount))

	if len(misses) == 0 {
		return result, nil
	}

	select {
	case c.taskChannel <- message[K]{keys: misses}:
	default:
	}

	return result, nil
}

func (c *cacheBatchKV[K, V]) consumeTask() {
	ticker := time.NewTicker(time.Second * 5)
	var processKeys = make(map[K]struct{}, c.ProcessPageSize)
	var keyCounter float64 = 0
	var missCounter float64 = 0
	for {
		select {
		case msg := <-c.taskChannel:
			for _, key := range msg.keys {
				if _, exist := c.cache.Get(key); !exist {
					if _, ok := processKeys[key]; !ok {
						missCounter++
						processKeys[key] = struct{}{}
					}
				}

				if len(processKeys) == c.ProcessPageSize {
					c.processTask(processKeys)
					processKeys = make(map[K]struct{}, c.ProcessPageSize)

					statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.taskqueue.full.rate", c.name), float64(len(c.taskChannel))/float64(c.taskCapacity))
					statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.taskqueue.len", c.name), float64(len(c.taskChannel)))

					statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.taskqueue.key.get_count", c.name), keyCounter)
					statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.taskqueue.miss_count", c.name), missCounter)

					statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.current_size", c.name), float64(c.cache.Size()))
					missCounter = 0
					keyCounter = 0
				}
				keyCounter++
			}
		case <-ticker.C:
			c.processTask(processKeys)

			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.taskqueue.full.rate", c.name), float64(len(c.taskChannel))/float64(c.taskCapacity))
			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.taskqueue.len", c.name), float64(len(c.taskChannel)))

			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.current_size", c.name), float64(c.cache.Size()))
			processKeys = make(map[K]struct{}, c.ProcessPageSize)
		}
	}
}

func (c *cacheBatchKV[K, V]) processTask(keys map[K]struct{}) {
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.source.req.size", c.name), float64(len(keys)))
	var keySlice []K
	for key := range keys {
		keySlice = append(keySlice, key)
	}
	if len(keys) == 0 {
		return
	}

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(c.taskTimeOut))
	defer cancel()

	err := c.limiter.Wait(ctx)
	if err != nil {
		return
	}
	start := time.Now()
	get, err := c.source.Get(ctx, keySlice)
	if err != nil {
		log.Errorf(ctx, "get from source %v", err)
		return
	}
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-predictor.cache.%s.source.rt", c.name), float64(time.Since(start).Milliseconds()))
	err = c.Set(ctx, get)
	if err != nil {
		log.Errorf(ctx, "set cache %v", err)
	}
}

func (c *cacheBatchKV[K, V]) Set(ctx context.Context, m map[K]V) error {

	if len(m) == 0 {
		return nil
	}

	var salt int = int(c.TTl / 5)
	for k, v := range m {
		ttlWithSalt := time.Duration(int(c.TTl) + random.RandInt(-salt, salt))
		if ok := c.cache.Set(k, v, ttlWithSalt); !ok {
			return fmt.Errorf("set cache failed, key: %v", k)
		}
	}

	if c.source == nil {
		return nil
	}
	return c.source.Set(ctx, m)
}

func (c *cacheBatchKV[K, V]) Del(ctx context.Context, keys []K) error {
	return nil
}
