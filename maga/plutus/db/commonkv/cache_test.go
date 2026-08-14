package cacheV2

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

type testKV struct{}

func (testKV) Get(context.Context, string) (string, error) { return "value", nil }
func (testKV) Set(context.Context, string, string) error   { return nil }
func (testKV) Del(context.Context, string) error           { return nil }

type testBatchKV struct{}

func (testBatchKV) Get(_ context.Context, keys []string) (map[string]string, error) {
	result := make(map[string]string, len(keys))
	for _, key := range keys {
		result[key] = key + "-value"
	}
	return result, nil
}
func (testBatchKV) Set(context.Context, map[string]string) error { return nil }
func (testBatchKV) Del(context.Context, []string) error          { return nil }

func TestNewCache(t *testing.T) {
	kv, err := NewCache[string, string](Cache{Policy: "lru", Capacity: 16, TTL: 1}, testKV{})
	assert.NoError(t, err)

	got, err := kv.Get(context.Background(), "key1")
	assert.NoError(t, err)
	assert.Equal(t, "value", got)
}

func TestNewBatchCache(t *testing.T) {
	kv, err := NewBatchCache[string, string](Cache{Policy: "lru", Capacity: 16, TTL: 1}, testBatchKV{})
	assert.NoError(t, err)

	got, err := kv.Get(context.Background(), []string{"a"})
	assert.NoError(t, err)
	assert.Equal(t, map[string]string{"a": "a-value"}, got)
}
