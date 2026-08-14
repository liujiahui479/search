package telemetrydb

import (
	"context"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
)

type telemetryKV[K comparable, V any] struct {
	prefix string
	name   string
	source db.KV[K, V]
}

func NewTelemetryKV[K comparable, V any](prefix, name string, source db.KV[K, V]) *telemetryKV[K, V] {
	return &telemetryKV[K, V]{
		prefix: prefix,
		name:   name,
		source: source,
	}
}

func (t telemetryKV[K, V]) Get(ctx context.Context, k K) (V, error) {
	now := time.Now()
	defer func() {
		duration := time.Since(now)
		statsd.Timing(t.bucketName("get"), duration)
	}()

	v, err := t.source.Get(ctx, k)
	return v, err
}

func (t telemetryKV[K, V]) Set(ctx context.Context, k K, v V) error {
	now := time.Now()
	defer func() {
		duration := time.Since(now)
		statsd.Timing(t.bucketName("set"), duration)
	}()

	return t.source.Set(ctx, k, v)
}

func (t telemetryKV[K, V]) Del(ctx context.Context, k K) error {
	now := time.Now()
	defer func() {
		duration := time.Since(now)
		statsd.Timing(t.bucketName("del"), duration)
	}()

	return t.source.Del(ctx, k)
}

func (t telemetryKV[K, V]) bucketName(method string) string {
	return strings.Join([]string{t.prefix, "kv", t.name, "method", method}, ".")
}
