package paginator

import (
	"context"
	"errors"
	"sync"

	"github.com/chenyanchen/db"
)

type paginatorKV[K comparable, V any] struct {
	source   db.BatchKV[K, V]
	pageSize int
}

func New[K comparable, V any](source db.BatchKV[K, V], pageSize int) *paginatorKV[K, V] {
	return &paginatorKV[K, V]{
		source:   source,
		pageSize: pageSize,
	}
}

func (r *paginatorKV[K, V]) Get(ctx context.Context, keys []K) (map[K]V, error) {
	if r.pageSize <= 0 {
		return r.source.Get(ctx, keys)
	}

	keysLen := len(keys)
	if keysLen == 0 {
		return make(map[K]V), nil
	}

	if r.pageSize >= keysLen {
		return r.source.Get(ctx, keys)
	}

	page := keysLen / r.pageSize
	if keysLen%r.pageSize != 0 {
		page++
	}

	wg := sync.WaitGroup{}
	wg.Add(page)
	errs := make([]error, page)
	maps := make([]map[K]V, page)
	for i := 0; i < page; i++ {
		go func(i int) {
			defer wg.Done()

			start := i * r.pageSize
			end := start + r.pageSize
			if end > keysLen {
				end = keysLen
			}
			pageRes, err := r.source.Get(ctx, keys[start:end])
			errs[i] = err
			maps[i] = pageRes
		}(i)
	}
	wg.Wait()

	return mergeMaps(keysLen, maps...), errors.Join(errs...)
}

func (r *paginatorKV[K, V]) Set(ctx context.Context, kvs map[K]V) error {
	return r.source.Set(ctx, kvs)
}

func (r *paginatorKV[K, V]) Del(ctx context.Context, keys []K) error {
	return r.source.Del(ctx, keys)
}

func mergeMaps[K comparable, V any](length int, maps ...map[K]V) map[K]V {
	result := make(map[K]V, length)
	for _, m := range maps {
		for key, value := range m {
			result[key] = value
		}
	}
	return result
}
