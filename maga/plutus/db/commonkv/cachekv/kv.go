package cachekv

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/chenyanchen/db"
	"github.com/maypok86/otter/v2"
)

type Option[K comparable, V any] func(kv *cacheKV[K, V])

func WithTTL[K comparable, V any](ttlFn func(K) time.Duration) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.ttlFn = ttlFn }
}

func WithExpires[K comparable, V any](ttl time.Duration) Option[K, V] {
	return WithTTL[K, V](func(K) time.Duration { return ttl })
}

func WithSmoothExpires[K comparable, V any](ttl time.Duration) Option[K, V] {
	return WithTTL[K, V](func(K) time.Duration {
		return time.Duration((0.5 + rand.Float64()) * float64(ttl)) //nolint:mnd
	})
}

func WithSource[K comparable, V any](source db.KV[K, V]) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.source = source }
}

func WithTelemetryFunc[K comparable, V any](keyFn func(K, string)) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.telFn = keyFn }
}

func AsLRU[K comparable, V any](capacity int) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.maximumSize = normalizeMaximumSize(capacity) }
}

func AsLFU[K comparable, V any](capacity int) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.maximumSize = normalizeMaximumSize(capacity) }
}

func AsFILO[K comparable, V any](capacity int) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.maximumSize = normalizeMaximumSize(capacity) }
}

func AsMRU[K comparable, V any](capacity int) Option[K, V] {
	return func(kv *cacheKV[K, V]) { kv.maximumSize = normalizeMaximumSize(capacity) }
}

type cacheKV[K comparable, V any] struct {
	cache       *otter.Cache[K, V]
	source      db.KV[K, V]
	ttlFn       func(K) time.Duration
	telFn       func(k K, scene string)
	maximumSize int
}

func New[K comparable, V any](options ...Option[K, V]) *cacheKV[K, V] {
	kv := &cacheKV[K, V]{}
	for _, opt := range options {
		opt(kv)
	}
	kv.cache = mustNewCache[K, V](kv.maximumSize, kv.ttlFn)
	return kv
}

func (c *cacheKV[K, V]) Get(ctx context.Context, key K) (V, error) {
	if value, ok := c.cache.GetIfPresent(key); ok {
		c.telemetry(key, "hit_mem")
		return value, nil
	}

	var zero V
	if c.source == nil {
		c.telemetry(key, "miss_mem")
		return zero, db.ErrNotFound
	}

	got, err := c.source.Get(ctx, key)
	if err != nil {
		c.telemetry(key, "miss_src")
		return got, fmt.Errorf("get from source: %w", err)
	}

	c.cache.Set(key, got)
	c.telemetry(key, "hit_src")
	return got, nil
}

func (c *cacheKV[K, V]) Set(ctx context.Context, key K, value V) error {
	c.cache.Set(key, value)
	if c.source != nil {
		return c.source.Set(ctx, key, value)
	}
	return nil
}

func (c *cacheKV[K, V]) Del(ctx context.Context, key K) error {
	c.cache.Invalidate(key)
	if c.source != nil {
		return c.source.Del(ctx, key)
	}
	return nil
}

func (c *cacheKV[K, V]) telemetry(key K, scene string) {
	if c.telFn != nil {
		c.telFn(key, scene)
	}
}

func mustNewCache[K comparable, V any](maximumSize int, ttlFn func(K) time.Duration) *otter.Cache[K, V] {
	opt := &otter.Options[K, V]{}
	if maximumSize > 0 {
		opt.MaximumSize = maximumSize
		opt.InitialCapacity = min(maximumSize, 16384)
	}
	if ttlFn != nil {
		opt.ExpiryCalculator = otter.ExpiryWritingFunc(func(entry otter.Entry[K, V]) time.Duration {
			return ttlFn(entry.Key)
		})
	}
	store, err := otter.New[K, V](opt)
	if err != nil {
		panic(fmt.Sprintf("cachekv: create otter cache: %v", err))
	}
	return store
}

func normalizeMaximumSize(capacity int) int {
	if capacity <= 0 {
		return 0
	}
	return capacity
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
