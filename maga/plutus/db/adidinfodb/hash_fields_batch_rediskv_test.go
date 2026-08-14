package adidinfodb

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis"
	redigo "github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/require"
)

func TestHashFieldsBatchRedisKVGet(t *testing.T) {
	ctx := context.Background()
	server, err := miniredis.Run()
	require.NoError(t, err)
	defer server.Close()

	server.HSet("key1", "cost", "1.23")
	server.HSet("key1", "click", "7")
	server.HSet("key1", "ignored", "x")
	server.HSet("key2", "click", "9")

	kv := &HashFieldsBatchRedisKV{
		Redis:    redigo.NewClient(&redigo.Options{Addr: server.Addr()}),
		Fields:   "cost, click, cost",
		PageSize: 1,
	}
	inited, err := kv.InitKV(nil)
	require.NoError(t, err)
	store := inited.(*HashFieldsBatchRedisKV)

	got, err := store.Get(ctx, []string{"key1", "key1", "key2", "missing", ""})
	require.NoError(t, err)

	require.Equal(t, map[string]string{"cost": "1.23", "click": "7"}, got["key1"])
	require.Equal(t, map[string]string{"click": "9"}, got["key2"])
	require.Contains(t, got, "missing")
	require.Nil(t, got["missing"])
	require.NotContains(t, got, "")
}

func TestHashFieldsBatchRedisKVInitRequiresFields(t *testing.T) {
	kv := &HashFieldsBatchRedisKV{}
	_, err := kv.InitKV(nil)
	require.Error(t, err)
}
