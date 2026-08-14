package mutexMap

import (
	"sync"
)

type MutexMap[K comparable, V any] struct {
	data  map[K]V
	mutex sync.RWMutex
}

func New[K comparable, V any]() *MutexMap[K, V] {
	return &MutexMap[K, V]{
		data: make(map[K]V),
	}
}

func (m *MutexMap[K, V]) Get(key K) V {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return m.data[key]
}

func (m *MutexMap[K, V]) GetWithExists(key K) (V, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	value, exists := m.data[key]
	return value, exists
}

func (m *MutexMap[K, V]) Set(key K, value V) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.data[key] = value
}

func (m *MutexMap[K, V]) Delete(key K) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	delete(m.data, key)
}

func (m *MutexMap[K, V]) GetAll() map[K]V {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make(map[K]V, len(m.data))
	for k, v := range m.data {
		result[k] = v
	}
	return result
}

func (m *MutexMap[K, V]) Clear() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.data = make(map[K]V)
}

func (m *MutexMap[K, V]) UpdateAll(data map[K]V) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.data = data
}

func (m *MutexMap[K, V]) Size() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return len(m.data)
}

func (m *MutexMap[K, V]) Keys() []K {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	keys := make([]K, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	return keys
}

func (m *MutexMap[K, V]) Values() []V {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	values := make([]V, 0, len(m.data))
	for _, v := range m.data {
		values = append(values, v)
	}
	return values
}

func (m *MutexMap[K, V]) Has(key K) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	_, exists := m.data[key]
	return exists
}

func (m *MutexMap[K, V]) Range(fn func(key K, value V) bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for k, v := range m.data {
		if !fn(k, v) {
			break
		}
	}
}

func (m *MutexMap[K, V]) UpdateFunc(key K, updateFn func(oldValue V, exists bool) (newValue V, shouldSet bool)) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	oldValue, exists := m.data[key]
	newValue, shouldSet := updateFn(oldValue, exists)
	if shouldSet {
		m.data[key] = newValue
	}
}
