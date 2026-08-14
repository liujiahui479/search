package mapIndex

import (
	"fmt"
	"math/rand"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/cowMap"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/mutexMap"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/shardedMap"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/syncMap"
)

const (
	benchmarkDataSize = 10000
	readRatio         = 0.9
)

var (
	goroutines = runtime.NumCPU()
)

func setupTestData() (keys []int64, values []string) {
	keys = make([]int64, benchmarkDataSize)
	values = make([]string, benchmarkDataSize)

	for i := 0; i < benchmarkDataSize; i++ {
		keys[i] = int64(i)
		values[i] = fmt.Sprintf("value_%d", i)
	}
	return
}

func BenchmarkMutexMap_Read(b *testing.B) {
	benchmarkRead(b, mutexMap.New[int64, string]())
}

func BenchmarkSyncMap_Read(b *testing.B) {
	benchmarkRead(b, syncMap.New[int64, string]())
}

func BenchmarkCOWMap_Read(b *testing.B) {
	benchmarkRead(b, cowMap.New[int64, string]())
}

func BenchmarkShardedMap_Read(b *testing.B) {
	benchmarkRead(b, shardedMap.New[int64, string](16))
}

func benchmarkRead(b *testing.B, m SafeMap[int64, string]) {
	keys, values := setupTestData()

	for i := 0; i < benchmarkDataSize; i++ {
		m.Set(keys[i], values[i])
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		key := keys[i%benchmarkDataSize]
		_ = m.Get(key)
	}
}

func BenchmarkMutexMap_ConcurrentRead(b *testing.B) {
	benchmarkConcurrentRead(b, mutexMap.New[int64, string]())
}

func BenchmarkSyncMap_ConcurrentRead(b *testing.B) {
	benchmarkConcurrentRead(b, syncMap.New[int64, string]())
}

func BenchmarkCOWMap_ConcurrentRead(b *testing.B) {
	benchmarkConcurrentRead(b, cowMap.New[int64, string]())
}

func BenchmarkShardedMap_ConcurrentRead(b *testing.B) {
	benchmarkConcurrentRead(b, shardedMap.New[int64, string](16))
}

func benchmarkConcurrentRead(b *testing.B, m SafeMap[int64, string]) {
	keys, values := setupTestData()

	for i := 0; i < benchmarkDataSize; i++ {
		m.Set(keys[i], values[i])
	}

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			key := keys[rand.Intn(benchmarkDataSize)]
			_ = m.Get(key)
		}
	})
}

func BenchmarkMutexMap_ReadHeavy(b *testing.B) {
	benchmarkReadHeavy(b, mutexMap.New[int64, string]())
}

func BenchmarkSyncMap_ReadHeavy(b *testing.B) {
	benchmarkReadHeavy(b, syncMap.New[int64, string]())
}

func BenchmarkCOWMap_ReadHeavy(b *testing.B) {
	benchmarkReadHeavy(b, cowMap.New[int64, string]())
}

func BenchmarkShardedMap_ReadHeavy(b *testing.B) {
	benchmarkReadHeavy(b, shardedMap.New[int64, string](16))
}

func benchmarkReadHeavy(b *testing.B, m SafeMap[int64, string]) {
	keys, values := setupTestData()

	for i := 0; i < benchmarkDataSize; i++ {
		m.Set(keys[i], values[i])
	}

	b.ResetTimer()
	b.ReportAllocs()

	var wg sync.WaitGroup
	operations := b.N

	readWorkers := int(float64(goroutines) * readRatio)
	if readWorkers < 1 {
		readWorkers = 1
	}

	readsPerWorker := int(float64(operations) * readRatio / float64(readWorkers))

	for i := 0; i < readWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < readsPerWorker; j++ {
				key := keys[rand.Intn(benchmarkDataSize)]
				_ = m.Get(key)
			}
		}()
	}

	writeWorkers := goroutines - readWorkers
	if writeWorkers > 0 {
		writesPerWorker := int(float64(operations) * (1 - readRatio) / float64(writeWorkers))

		for i := 0; i < writeWorkers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < writesPerWorker; j++ {
					key := int64(rand.Intn(benchmarkDataSize))
					value := "updated_" + strconv.Itoa(j)
					m.Set(key, value)
				}
			}()
		}
	}

	wg.Wait()
}

func BenchmarkMutexMap_Write(b *testing.B) {
	benchmarkWrite(b, mutexMap.New[int64, string]())
}

func BenchmarkSyncMap_Write(b *testing.B) {
	benchmarkWrite(b, syncMap.New[int64, string]())
}

func BenchmarkCOWMap_Write(b *testing.B) {
	benchmarkWrite(b, cowMap.New[int64, string]())
}

func BenchmarkShardedMap_Write(b *testing.B) {
	benchmarkWrite(b, shardedMap.New[int64, string](16))
}

func benchmarkWrite(b *testing.B, m SafeMap[int64, string]) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		key := int64(i % benchmarkDataSize)
		value := "value_" + strconv.Itoa(i)
		m.Set(key, value)
	}
}

func BenchmarkMutexMap_UpdateAll(b *testing.B) {
	benchmarkUpdateAll(b, mutexMap.New[int64, string]())
}

func BenchmarkSyncMap_UpdateAll(b *testing.B) {
	benchmarkUpdateAll(b, syncMap.New[int64, string]())
}

func BenchmarkCOWMap_UpdateAll(b *testing.B) {
	benchmarkUpdateAll(b, cowMap.New[int64, string]())
}

func BenchmarkShardedMap_UpdateAll(b *testing.B) {
	benchmarkUpdateAll(b, shardedMap.New[int64, string](16))
}

func benchmarkUpdateAll(b *testing.B, m SafeMap[int64, string]) {

	testData := make(map[int64]string, benchmarkDataSize)
	for i := 0; i < benchmarkDataSize; i++ {
		testData[int64(i)] = fmt.Sprintf("value_%d", i)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		m.UpdateAll(testData)
	}

	b.StopTimer()
	b.ReportMetric(float64(benchmarkDataSize*b.N), "items-updated")
}

func TestRealWorldScenario(t *testing.T) {
	scenarios := []struct {
		name string
		m    SafeMap[int64, string]
	}{
		{"MutexMap", mutexMap.New[int64, string]()},
		{"SyncMap", syncMap.New[int64, string]()},
		{"COWMap", cowMap.New[int64, string]()},
		{"ShardedMap", shardedMap.New[int64, string](16)},
	}

	for _, scenario := range scenarios {
		t.Run(scenario.name, func(t *testing.T) {
			testRealWorldScenario(t, scenario.m)
		})
	}
}

func testRealWorldScenario(t *testing.T, m SafeMap[int64, string]) {
	const (
		duration      = 2 * time.Second
		numGoroutines = 16
		dataSize      = 1000
	)

	for i := 0; i < dataSize; i++ {
		m.Set(int64(i), fmt.Sprintf("value_%d", i))
	}

	start := time.Now()
	var wg sync.WaitGroup
	var readOps, writeOps int64

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			localReadOps := int64(0)
			localWriteOps := int64(0)

			for time.Since(start) < duration {
				if rand.Float64() < readRatio {

					key := int64(rand.Intn(dataSize))
					_ = m.Get(key)
					localReadOps++
				} else {

					key := int64(rand.Intn(dataSize))
					value := fmt.Sprintf("updated_%d", time.Now().UnixNano())
					m.Set(key, value)
					localWriteOps++
				}
			}

			readOps += localReadOps
			writeOps += localWriteOps
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)

	readOpsPerSec := float64(readOps) / elapsed.Seconds()
	writeOpsPerSec := float64(writeOps) / elapsed.Seconds()

	t.Logf("Duration: %v", elapsed)
	t.Logf("Read ops: %d (%.0f ops/sec)", readOps, readOpsPerSec)
	t.Logf("Write ops: %d (%.0f ops/sec)", writeOps, writeOpsPerSec)
	t.Logf("Total ops: %d (%.0f ops/sec)", readOps+writeOps, (float64(readOps+writeOps))/elapsed.Seconds())
}
