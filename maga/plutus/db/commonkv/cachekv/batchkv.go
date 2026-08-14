package cachekv

import (
	"context"
	"errors"
	"fmt"

	"github.com/chenyanchen/db"
)

type cacheBatchKV[K comparable, V any] struct {
	cache  db.KV[K, V]
	source db.BatchKV[K, V]
}

func NewBatch[K comparable, V any](source db.BatchKV[K, V], options ...Option[K, V]) *cacheBatchKV[K, V] {
	return &cacheBatchKV[K, V]{
		cache:  New(options...),
		source: source,
	}
}

func (c *cacheBatchKV[K, V]) Get(ctx context.Context, keys []K) (map[K]V, error) {
	if len(keys) == 0 {
		return map[K]V{}, nil
	}

	result := make(map[K]V, len(keys))
	misses := make([]K, 0, len(keys))

	for _, key := range keys {
		value, err := c.cache.Get(ctx, key)
		if err == nil {
			result[key] = value
			continue
		}
		if errors.Is(err, db.ErrNotFound) {
			misses = append(misses, key)
			continue
		}
		return nil, err
	}

	if len(misses) == 0 || c.source == nil {
		return result, nil
	}

	fresh, err := c.source.Get(ctx, misses)
	if err != nil {
		return result, err
	}

	for key, value := range fresh {
		result[key] = value
		if err = c.cache.Set(ctx, key, value); err != nil {
			return nil, fmt.Errorf("set cache: %w", err)
		}
	}
	return result, nil
}

func (c *cacheBatchKV[K, V]) Set(ctx context.Context, kvs map[K]V) error {
	if len(kvs) == 0 {
		return nil
	}

	for key, value := range kvs {
		if err := c.cache.Set(ctx, key, value); err != nil {
			return fmt.Errorf("set cache: %w", err)
		}
	}

	if c.source == nil {
		return nil
	}
	return c.source.Set(ctx, kvs)
}

func (c *cacheBatchKV[K, V]) Del(ctx context.Context, keys []K) error {
	if len(keys) == 0 {
		return nil
	}

	for _, key := range keys {
		if err := c.cache.Del(ctx, key); err != nil {
			return fmt.Errorf("del cache: %w", err)
		}
	}

	if c.source == nil {
		return nil
	}
	return c.source.Del(ctx, keys)
}
