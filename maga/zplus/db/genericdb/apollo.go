package genericdb

import (
	"context"
	"errors"
	"sync"
	"time"

	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

type apolloKV[T any] struct {
	m map[string]T

	mu sync.RWMutex

	parseFunc parseFunc[T]

	namespace string
}

func NewApolloKV[T any](namespace string, parseFunc parseFunc[T]) (*apolloKV[T], error) {
	if parseFunc == nil {
		return nil, errors.New("parseFunc is nil")
	}

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(time.Second))
	defer cancel()
	err := config.SubscribeToNamespaces(ctx, namespace)
	if err != nil {
		return nil, err
	}

	storage := &apolloKV[T]{
		m:         make(map[string]T),
		parseFunc: parseFunc,
		namespace: namespace,
	}

	config.MonitorNamespace(namespace, func(key string, changeType config.ChangeType, change *config.Change) {
		ctx := context.Background()
		switch changeType {
		case config.ADD:
			return
		case config.MODIFY:
		case config.DELETE:
			_ = storage.Del(ctx, key)
			return
		}

		_, ok := storage.get(key)
		if !ok {
			return
		}

		v, err := storage.parseFunc(byteconv.StringToBytes(change.NewValue))
		if err != nil {

			return
		}

		_ = storage.Set(ctx, key, v)
	})

	return storage, nil
}

func (s *apolloKV[T]) Get(ctx context.Context, key string) (T, error) {
	v, ok := s.get(key)
	if ok {
		return v, nil
	}

	v, err := s.parseFunc(byteconv.StringToBytes(config.GetStringByNamespace(s.namespace, key, "")))
	if err != nil {
		return v, err
	}

	_ = s.Set(ctx, key, v)

	return v, nil
}

func (s *apolloKV[T]) get(key string) (T, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.m[key]
	return v, ok
}

func (s *apolloKV[T]) Set(ctx context.Context, key string, value T) error {
	s.mu.Lock()
	s.m[key] = value
	s.mu.Unlock()
	return nil
}

func (s *apolloKV[T]) Del(ctx context.Context, key string) error {
	s.mu.Lock()
	delete(s.m, key)
	s.mu.Unlock()
	return nil
}
