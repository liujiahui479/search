package cacheV2

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/commonkv/cachekv"
)

const (
	cachePolicyNone = ""
	cachePolicyLRU  = "lru"
	cachePolicyLFU  = "lfu"
	cachePolicyMRU  = "mru"
)

const optLen = 3

type Cache struct {
	Name     string
	Policy   string
	Capacity int
	TTL      int
	Smooth   bool
}

func NewCache[K comparable, V any](opt Cache, source db.KV[K, V]) (db.KV[K, V], error) {
	opts, err := generateOptions[K, V](opt)
	if err != nil {
		return nil, err
	}
	if source != nil {
		opts = append(opts, cachekv.WithSource(source))
	}
	return cachekv.New[K, V](opts...), nil
}

func NewBatchCache[K comparable, V any](opt Cache, source db.BatchKV[K, V]) (db.BatchKV[K, V], error) {
	opts, err := generateOptions[K, V](opt)
	if err != nil {
		return nil, err
	}
	return cachekv.NewBatch[K, V](source, opts...), nil
}

func generateOptions[K comparable, V any](config Cache) ([]cachekv.Option[K, V], error) {
	opts := make([]cachekv.Option[K, V], 0, optLen)

	switch config.Policy {
	case cachePolicyNone:
	case cachePolicyLRU:
		opts = append(opts, cachekv.AsLRU[K, V](config.Capacity))
	case cachePolicyLFU:
		log.Warnf(context.Background(), "cacheV2: policy=%s is not implemented by otter backend, fallback to lru, cache=%s", config.Policy, config.Name)
		opts = append(opts, cachekv.AsLRU[K, V](config.Capacity))
	case cachePolicyMRU:
		log.Warnf(context.Background(), "cacheV2: policy=%s is not implemented by otter backend, fallback to lru, cache=%s", config.Policy, config.Name)
		opts = append(opts, cachekv.AsLRU[K, V](config.Capacity))
	default:
		return nil, fmt.Errorf("invalid cache policy: %s", config.Policy)
	}

	if config.TTL > 0 {
		if config.Smooth {
			opts = append(opts, cachekv.WithSmoothExpires[K, V](intToSeconds(config.TTL)))
		} else {
			opts = append(opts, cachekv.WithExpires[K, V](intToSeconds(config.TTL)))
		}
	}
	return opts, nil
}

func cacheTelemetry(opt Cache, scene string) {
	statsd.Increment(strings.Join([]string{
		zae.Service(),
		"kv.cache", opt.Name,
		"policy", opt.Policy,
		"ttl", intToSeconds(opt.TTL).String(),
		"scene", scene,
	}, "."))
}

func intToSeconds(seconds int) time.Duration {
	return time.Duration(seconds) * time.Second
}
