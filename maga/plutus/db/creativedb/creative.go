package creativedb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/maypok86/otter/v2"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/redis"
)

const (
	redisKeyFormat       = "creative_cache:%d"
	KafkaCreativeFullEnd = "CREATIVE_FULL_END"
	kafkaRecv            = "%s.kafka.recv.%s.count"
)

type RedisKV struct {
	CacheConf cache.Cache    `inject:"cache"`
	Redis     redis.Client   `inject:"Redis"`
	Kafka     kafka.Consumer `inject:"kafkaConsumer"`
	Cache     *otter.Cache[int64, *AdCreativeInfo]
	missCh    chan int64
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	if r.CacheConf.Capacity <= 0 {
		return nil, errors.New("cache capacity must be 0")
	}

	var err error
	opt := &otter.Options[int64, *AdCreativeInfo]{
		MaximumSize:      r.CacheConf.Capacity,
		ExpiryCalculator: otter.ExpiryWriting[int64, *AdCreativeInfo](time.Duration(r.CacheConf.TTL) * time.Second),
		InitialCapacity:  5000,
	}
	r.missCh = make(chan int64, 65535)
	store, err := otter.New[int64, *AdCreativeInfo](opt)
	if err != nil {
		return nil, fmt.Errorf("otter cache new error %v", err)
	}
	r.Cache = store

	go r.asyncUpdateCacheByKafka()
	go r.asyncUpdateCacheByRedis()
	return r, nil
}

func redisKey(creativeID int64) string {
	return fmt.Sprintf(redisKeyFormat, creativeID)
}

func (r *RedisKV) Preview(ctx context.Context, creativeID int64) (*AdCreativeInfo, error) {
	creativeInfo, err := r.Cache.Get(ctx, creativeID, otter.LoaderFunc[int64, *AdCreativeInfo](r.getFromRedis))
	if err == nil && creativeInfo != nil {
		return creativeInfo, nil
	}
	return nil, nil
}

func (r *RedisKV) Get(_ context.Context, creativeID int64) (*AdCreativeInfo, error) {
	creativeInfo, ok := r.Cache.GetIfPresent(creativeID)
	if ok && creativeInfo != nil {
		return creativeInfo, nil
	}
	select {
	case r.missCh <- creativeID:
	default:
	}
	return nil, nil
}

func (r *RedisKV) asyncUpdateCacheByRedis() {
	ctx := context.Background()
	for creativeID := range r.missCh {
		cacheCreativeInfo, ok := r.Cache.GetIfPresent(creativeID)
		if ok && cacheCreativeInfo != nil {
			continue
		}
		cacheCreativeInfo, _ = r.getFromRedis(ctx, creativeID)
		if cacheCreativeInfo != nil {
			r.Cache.Set(creativeID, cacheCreativeInfo)
		}
	}
}

func (r *RedisKV) Set(_ context.Context, _ int64, _ *AdCreativeInfo) error {
	panic("implement me")
}

func (r *RedisKV) Del(_ context.Context, _ int64) error {
	panic("implement me")
}

func (r *RedisKV) getFromRedis(ctx context.Context, creativeID int64) (*AdCreativeInfo, error) {
	key := redisKey(creativeID)
	str, e := r.Redis.Get(ctx, key).Result()
	if e != nil {
		return nil, e
	}
	creativeInfo, err := NewAdCreativeInfoFromJSON(ctx, []byte(str))
	if err != nil {
		log.Errorf(ctx, "[CreativeKV] adID: %d unmarshal creativeInfo: %s fail err: %v", creativeID, str, e)
		return nil, e
	}
	return creativeInfo, nil
}

func (r *RedisKV) asyncUpdateCacheByKafka() {
	defer func() {
		_ = r.Kafka.Close()
	}()

	ctx := context.Background()

	for {
		if creativeInfo := r.poll(ctx); creativeInfo != nil && creativeInfo.MessageType != KafkaCreativeFullEnd {
			if c, ok := r.Cache.GetIfPresent(creativeInfo.CreativeID); ok && c != nil && (creativeInfo.MessageVersion > c.MessageVersion) {
				r.Cache.Set(creativeInfo.CreativeID, creativeInfo)
			}
		}
	}
}

func (r *RedisKV) poll(ctx context.Context) *AdCreativeInfo {
	select {
	case msg := <-r.Kafka.Messages():
		if msg != nil {
			statsd.Increment(fmt.Sprintf(kafkaRecv, zae.Service(), "creative"))
			if creative, err := NewAdCreativeInfoFromJSON(ctx, msg.Value); err == nil {
				return creative
			} else {
				log.Errorf(ctx, "cache: creative info parse error [%s]%s", err.Error(), string(msg.Value))
				return nil
			}
		}
	case <-time.After(text.N1K * time.Millisecond):
	}
	return nil
}

func NewAdCreativeInfoFromJSON(ctx context.Context, bytes []byte) (*AdCreativeInfo, error) {
	creative := &AdCreativeInfo{}
	if e := json.Unmarshal(bytes, creative); e != nil {
		return nil, e
	}
	if creative.MessageType == KafkaCreativeFullEnd {
		return creative, nil
	}

	if !creative.Parse(ctx) {
		return nil, errors.New("creative parse fields failed")
	}
	return creative, nil
}
