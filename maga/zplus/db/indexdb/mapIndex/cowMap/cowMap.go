package cowMap

import (
	"sync"
	"sync/atomic"
)

type COWMap[K comparable, V any] struct {
	data atomic.Value
	mu   sync.Mutex
}

func New[K comparable, V any]() *COWMap[K, V] {
	m := &COWMap[K, V]{}
	m.data.Store(make(map[K]V))
	return m
}

func (c *COWMap[K, V]) Get(key K) V {
	data := c.data.Load().(map[K]V)
	return data[key]
}

func (c *COWMap[K, V]) GetWithExists(key K) (V, bool) {
	data := c.data.Load().(map[K]V)
	value, exists := data[key]
	return value, exists
}

func (c *COWMap[K, V]) Set(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	oldData := c.data.Load().(map[K]V)
	newData := make(map[K]V, len(oldData)+1)

	for k, v := range oldData {
		newData[k] = v
	}
	newData[key] = value

	c.data.Store(newData)
}

func (c *COWMap[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()

	oldData := c.data.Load().(map[K]V)
	if _, exists := oldData[key]; !exists {
		return
	}

	newData := make(map[K]V, len(oldData)-1)
	for k, v := range oldData {
		if k != key {
			newData[k] = v
		}
	}

	c.data.Store(newData)
}

func (c *COWMap[K, V]) GetAll() map[K]V {
	data := c.data.Load().(map[K]V)

	return data
}

func (c *COWMap[K, V]) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data.Store(make(map[K]V))
}

func (c *COWMap[K, V]) UpdateAll(data map[K]V) {
	c.mu.Lock()
	defer c.mu.Unlock()

	newData := make(map[K]V, len(data))
	for k, v := range data {
		newData[k] = v
	}

	c.data.Store(newData)
}

func (c *COWMap[K, V]) Size() int {
	data := c.data.Load().(map[K]V)
	return len(data)
}

func (c *COWMap[K, V]) Keys() []K {
	data := c.data.Load().(map[K]V)
	keys := make([]K, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	return keys
}

func (c *COWMap[K, V]) Values() []V {
	data := c.data.Load().(map[K]V)
	values := make([]V, 0, len(data))
	for _, v := range data {
		values = append(values, v)
	}
	return values
}

func (c *COWMap[K, V]) Has(key K) bool {
	data := c.data.Load().(map[K]V)
	_, exists := data[key]
	return exists
}

func (c *COWMap[K, V]) Range(fn func(key K, value V) bool) {
	data := c.data.Load().(map[K]V)
	for k, v := range data {
		if !fn(k, v) {
			break
		}
	}
}
