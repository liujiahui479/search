package mutexindex

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"
)

var commonMap map[string]int = make(map[string]int)

func setupTestData1(numEntries int) {
	for i := 0; i < numEntries; i++ {
		contentKey := fmt.Sprintf("key%d", i)
		commonMap[contentKey] = i
	}
}

func BenchmarkSeparateGetCPAndApplyCP1Data(b *testing.B) {
	setupTestData1(50000)

	qpsGet := 50000
	duration := 10 * time.Second

	var getCPCount int64
	var getCPTime int64

	stopCh := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(time.Second / time.Duration(qpsGet))
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				start := time.Now()
				contentKey := fmt.Sprintf("key%d", rand.Intn(50000))
				_ = commonMap[contentKey]
				elapsed := time.Since(start).Nanoseconds()

				getCPCount++
				getCPTime += elapsed
			}
		}
	}()

	time.Sleep(duration)
	close(stopCh)
	wg.Wait()

	fmt.Printf("GetCP - Total Calls: %d, Total Time: %d ns, Avg Time: %.2f ns\n", getCPCount, getCPTime, float64(getCPTime)/float64(getCPCount))
}
