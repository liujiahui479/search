package shardedMap

import (
	"hash/fnv"
	"sync"
	"unsafe"
)

type ShardedMap[K comparable, V any] struct {
	shards []shard[K, V]
	mask   uint32
}

type shard[K comparable, V any] struct {
	data  map[K]V
	mutex sync.RWMutex
}

func New[K comparable, V any](shardCount int) *ShardedMap[K, V] {

	if shardCount <= 0 {
		shardCount = 16
	}
	for i := 1; i < shardCount; i <<= 1 {
		if i >= shardCount {
			shardCount = i
			break
		}
	}

	shards := make([]shard[K, V], shardCount)
	for i := range shards {
		shards[i].data = make(map[K]V)
	}

	return &ShardedMap[K, V]{
		shards: shards,
		mask:   uint32(shardCount - 1),
	}
}

func (s *ShardedMap[K, V]) getShard(key K) *shard[K, V] {
	hash := s.hash(key)
	return &s.shards[hash&s.mask]
}

func (s *ShardedMap[K, V]) hash(key K) uint32 {
	switch k := any(key).(type) {
	case int:
		return uint32(k)
	case int8:
		return uint32(k)
	case int16:
		return uint32(k)
	case int32:
		return uint32(k)
	case int64:
		return uint32(k) ^ uint32(k>>32)
	case uint:
		return uint32(k)
	case uint8:
		return uint32(k)
	case uint16:
		return uint32(k)
	case uint32:
		return k
	case uint64:
		return uint32(k) ^ uint32(k>>32)
	case string:
		hasher := fnv.New32a()
		hasher.Write([]byte(k))
		return hasher.Sum32()
	default:

		size := unsafe.Sizeof(key)
		ptr := unsafe.Pointer(&key)
		bytes := unsafe.Slice((*byte)(ptr), size)

		hasher := fnv.New32a()
		hasher.Write(bytes)
		return hasher.Sum32()
	}
}

func (s *ShardedMap[K, V]) Get(key K) V {
	shard := s.getShard(key)
	shard.mutex.RLock()
	defer shard.mutex.RUnlock()
	return shard.data[key]
}

func (s *ShardedMap[K, V]) GetWithExists(key K) (V, bool) {
	shard := s.getShard(key)
	shard.mutex.RLock()
	defer shard.mutex.RUnlock()
	value, exists := shard.data[key]
	return value, exists
}

func (s *ShardedMap[K, V]) Set(key K, value V) {
	shard := s.getShard(key)
	shard.mutex.Lock()
	defer shard.mutex.Unlock()
	shard.data[key] = value
}

func (s *ShardedMap[K, V]) Delete(key K) {
	shard := s.getShard(key)
	shard.mutex.Lock()
	defer shard.mutex.Unlock()
	delete(shard.data, key)
}

func (s *ShardedMap[K, V]) GetAll() map[K]V {
	result := make(map[K]V)
	for i := range s.shards {
		s.shards[i].mutex.RLock()
		for k, v := range s.shards[i].data {
			result[k] = v
		}
		s.shards[i].mutex.RUnlock()
	}
	return result
}

func (s *ShardedMap[K, V]) Clear() {
	for i := range s.shards {
		s.shards[i].mutex.Lock()
		s.shards[i].data = make(map[K]V)
		s.shards[i].mutex.Unlock()
	}
}

func (s *ShardedMap[K, V]) UpdateAll(data map[K]V) {

	for i := range s.shards {
		s.shards[i].mutex.Lock()
		s.shards[i].data = make(map[K]V)
		s.shards[i].mutex.Unlock()
	}

	for k, v := range data {
		shard := s.getShard(k)
		shard.mutex.Lock()
		shard.data[k] = v
		shard.mutex.Unlock()
	}
}

func (s *ShardedMap[K, V]) Size() int {
	total := 0
	for i := range s.shards {
		s.shards[i].mutex.RLock()
		total += len(s.shards[i].data)
		s.shards[i].mutex.RUnlock()
	}
	return total
}

func (s *ShardedMap[K, V]) Keys() []K {
	var keys []K
	for i := range s.shards {
		s.shards[i].mutex.RLock()
		for k := range s.shards[i].data {
			keys = append(keys, k)
		}
		s.shards[i].mutex.RUnlock()
	}
	return keys
}

func (s *ShardedMap[K, V]) Values() []V {
	var values []V
	for i := range s.shards {
		s.shards[i].mutex.RLock()
		for _, v := range s.shards[i].data {
			values = append(values, v)
		}
		s.shards[i].mutex.RUnlock()
	}
	return values
}

func (s *ShardedMap[K, V]) Has(key K) bool {
	shard := s.getShard(key)
	shard.mutex.RLock()
	defer shard.mutex.RUnlock()
	_, exists := shard.data[key]
	return exists
}

func (s *ShardedMap[K, V]) Range(fn func(key K, value V) bool) {
	for i := range s.shards {
		s.shards[i].mutex.RLock()
		for k, v := range s.shards[i].data {
			if !fn(k, v) {
				s.shards[i].mutex.RUnlock()
				return
			}
		}
		s.shards[i].mutex.RUnlock()
	}
}

func (s *ShardedMap[K, V]) GetShardCount() int {
	return len(s.shards)
}

func (s *ShardedMap[K, V]) GetShardStats() []int {
	stats := make([]int, len(s.shards))
	for i := range s.shards {
		s.shards[i].mutex.RLock()
		stats[i] = len(s.shards[i].data)
		s.shards[i].mutex.RUnlock()
	}
	return stats
}
