package telemetrydb

import (
	"context"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
)

type telemetryBatchKV[K comparable, V any] struct {
	prefix string
	name   string
	source db.BatchKV[K, V]
}

func NewTelemetryBatchKV[K comparable, V any](prefix, name string, source db.BatchKV[K, V]) *telemetryBatchKV[K, V] {
	return &telemetryBatchKV[K, V]{
		prefix: prefix,
		name:   name,
		source: source,
	}
}

func (t telemetryBatchKV[K, V]) Get(ctx context.Context, keys []K) (map[K]V, error) {
	now := time.Now()
	defer func() {
		duration := time.Since(now)
		statsd.Timing(t.bucketName("get"), duration)
	}()

	v, err := t.source.Get(ctx, keys)
	return v, err
}

func (t telemetryBatchKV[K, V]) Set(ctx context.Context, kvs map[K]V) error {
	now := time.Now()
	defer func() {
		duration := time.Since(now)
		statsd.Timing(t.bucketName("set"), duration)
	}()

	return t.source.Set(ctx, kvs)
}

func (t telemetryBatchKV[K, V]) Del(ctx context.Context, keys []K) error {
	now := time.Now()
	defer func() {
		duration := time.Since(now)
		statsd.Timing(t.bucketName("del"), duration)
	}()

	return t.source.Del(ctx, keys)
}

func (t telemetryBatchKV[K, V]) bucketName(method string) string {
	return strings.Join([]string{t.prefix, "batchkv", t.name, "method", method}, ".")
}
