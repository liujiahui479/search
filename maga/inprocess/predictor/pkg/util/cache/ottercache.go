package cache

import (
	"context"
	"time"

	"github.com/maypok86/otter"
)

type GetData[K comparable, V any] func(context.Context, K) (V, error)

type CacheComponent[K comparable, V any] struct {
	Cache   *otter.Cache[K, V]
	GetData GetData[K, V]
	Name    string
}

func NewGenericCache[K comparable, V any](opt Cache, name string, getData GetData[K, V]) (*CacheComponent[K, V], error) {

	cache, err := otter.MustBuilder[K, V](opt.Capacity).
		WithTTL(time.Duration(opt.TTL) * time.Second).
		CollectStats().
		Build()
	if err != nil {
		return nil, err
	}
	return &CacheComponent[K, V]{Cache: &cache, GetData: getData, Name: name}, nil
}

func (c *CacheComponent[K, V]) Set(key K, value V) {
	c.Cache.Set(key, value)
}

func (c *CacheComponent[K, V]) Get(ctx context.Context, key K) (V, error) {
	value, ok := c.Cache.Get(key)
	if ok {
		return value, nil
	}
	value, err := c.GetData(ctx, key)
	if err != nil {
		return value, err
	}
	c.Cache.Set(key, value)
	return value, nil
}

func (c *CacheComponent[K, V]) Delete(key K) {
	c.Cache.Delete(key)
}

func (c *CacheComponent[K, V]) Close() {
	c.Cache.Close()
}
