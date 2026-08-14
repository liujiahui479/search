package cachekv

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/chenyanchen/db"
	"github.com/stretchr/testify/assert"
)

type mockKVStore[K comparable, V any] struct {
	GetFunc func(ctx context.Context, k K) (V, error)
	SetFunc func(ctx context.Context, k K, v V) error
	DelFunc func(ctx context.Context, k K) error
}

func (s mockKVStore[K, V]) Get(ctx context.Context, k K) (V, error) { return s.GetFunc(ctx, k) }
func (s mockKVStore[K, V]) Set(ctx context.Context, k K, v V) error { return s.SetFunc(ctx, k, v) }
func (s mockKVStore[K, V]) Del(ctx context.Context, k K) error      { return s.DelFunc(ctx, k) }

func TestCacheKVGet(t *testing.T) {
	tests := []struct {
		name    string
		cache   *cacheKV[string, string]
		key     string
		want    string
		wantErr assert.ErrorAssertionFunc
	}{
		{
			name: "cache hit",
			cache: func() *cacheKV[string, string] {
				kv := New[string, string]()
				kv.cache.Set("key1", "val1")
				return kv
			}(),
			key:     "key1",
			want:    "val1",
			wantErr: assert.NoError,
		},
		{
			name:    "no source",
			cache:   New[string, string](),
			key:     "missing",
			wantErr: assert.Error,
		},
		{
			name: "source error",
			cache: New[string, string](WithSource[string, string](mockKVStore[string, string]{
				GetFunc: func(context.Context, string) (string, error) { return "", errors.New("inner error") },
				SetFunc: func(context.Context, string, string) error { return nil },
				DelFunc: func(context.Context, string) error { return nil },
			})),
			key:     "missing",
			wantErr: assert.Error,
		},
		{
			name: "source hit",
			cache: New[string, string](WithSource[string, string](mockKVStore[string, string]{
				GetFunc: func(context.Context, string) (string, error) { return "val1", nil },
				SetFunc: func(context.Context, string, string) error { return nil },
				DelFunc: func(context.Context, string) error { return nil },
			})),
			key:     "key1",
			want:    "val1",
			wantErr: assert.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.cache.Get(context.Background(), tt.key)
			if !tt.wantErr(t, err, fmt.Sprintf("Get(%v)", tt.key)) {
				return
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestCacheKVSetAndDel(t *testing.T) {
	kv := New[string, string](WithExpires[string, string](time.Minute))
	assert.NoError(t, kv.Set(context.Background(), "key1", "val1"))

	got, err := kv.Get(context.Background(), "key1")
	assert.NoError(t, err)
	assert.Equal(t, "val1", got)

	assert.NoError(t, kv.Del(context.Background(), "key1"))
	_, err = kv.Get(context.Background(), "key1")
	assert.ErrorIs(t, err, db.ErrNotFound)
}
