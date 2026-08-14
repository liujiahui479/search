package cachekv

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockBatchKVStore[K comparable, V any] struct {
	GetFunc func(ctx context.Context, keys []K) (map[K]V, error)
	SetFunc func(ctx context.Context, kvs map[K]V) error
	DelFunc func(ctx context.Context, keys []K) error
}

func (s mockBatchKVStore[K, V]) Get(ctx context.Context, keys []K) (map[K]V, error) {
	return s.GetFunc(ctx, keys)
}

func (s mockBatchKVStore[K, V]) Set(ctx context.Context, kvs map[K]V) error {
	return s.SetFunc(ctx, kvs)
}

func (s mockBatchKVStore[K, V]) Del(ctx context.Context, keys []K) error {
	return s.DelFunc(ctx, keys)
}

func TestCacheBatchKVGet(t *testing.T) {
	batch := NewBatch[string, string](mockBatchKVStore[string, string]{
		GetFunc: func(_ context.Context, keys []string) (map[string]string, error) {
			result := make(map[string]string, len(keys))
			for _, key := range keys {
				result[key] = key + "-value"
			}
			return result, nil
		},
		SetFunc: func(context.Context, map[string]string) error { return nil },
		DelFunc: func(context.Context, []string) error { return nil },
	}, WithExpires[string, string](0))

	got, err := batch.Get(context.Background(), []string{"a", "b"})
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "a-value", "b": "b-value"}, got)

	got, err = batch.Get(context.Background(), []string{"a", "b"})
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "a-value", "b": "b-value"}, got)
}
