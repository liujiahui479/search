package syncMap

import (
	"sync"
)

type SyncMap[K comparable, V any] struct {
	data sync.Map
}

func New[K comparable, V any]() *SyncMap[K, V] {
	return &SyncMap[K, V]{}
}

func (s *SyncMap[K, V]) Get(key K) V {
	if value, ok := s.data.Load(key); ok {
		return value.(V)
	}
	var zero V
	return zero
}

func (s *SyncMap[K, V]) GetWithExists(key K) (V, bool) {
	if value, ok := s.data.Load(key); ok {
		return value.(V), true
	}
	var zero V
	return zero, false
}

func (s *SyncMap[K, V]) Set(key K, value V) {
	s.data.Store(key, value)
}

func (s *SyncMap[K, V]) Delete(key K) {
	s.data.Delete(key)
}

func (s *SyncMap[K, V]) GetAll() map[K]V {
	result := make(map[K]V)
	s.data.Range(func(key, value any) bool {
		result[key.(K)] = value.(V)
		return true
	})
	return result
}

func (s *SyncMap[K, V]) Clear() {
	s.data.Range(func(key, value any) bool {
		s.data.Delete(key)
		return true
	})
}

func (s *SyncMap[K, V]) UpdateAll(data map[K]V) {

	s.data.Range(func(key, value any) bool {
		s.data.Delete(key)
		return true
	})

	for k, v := range data {
		s.data.Store(k, v)
	}
}

func (s *SyncMap[K, V]) Size() int {
	count := 0
	s.data.Range(func(key, value any) bool {
		count++
		return true
	})
	return count
}

func (s *SyncMap[K, V]) Keys() []K {
	keys := make([]K, 0)
	s.data.Range(func(key, value any) bool {
		keys = append(keys, key.(K))
		return true
	})
	return keys
}

func (s *SyncMap[K, V]) Values() []V {
	values := make([]V, 0)
	s.data.Range(func(key, value any) bool {
		values = append(values, value.(V))
		return true
	})
	return values
}

func (s *SyncMap[K, V]) Has(key K) bool {
	_, exists := s.data.Load(key)
	return exists
}

func (s *SyncMap[K, V]) Range(fn func(key K, value V) bool) {
	s.data.Range(func(key, value any) bool {
		return fn(key.(K), value.(V))
	})
}
