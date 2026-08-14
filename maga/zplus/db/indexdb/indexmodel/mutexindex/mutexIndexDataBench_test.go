package mutexindex

import (
	"fmt"
	"math/rand"
	"sync"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func randomCPData(contentKey string, id int) *indexmodel.CPData {
	return &indexmodel.CPData{
		CreativePromotion: md.NewCreativePromotion(&md.Creative{
			Content:    contentKey,
			CreativeID: int64(id),
		}, nil),
		Version:     rand.Int63n(100),
		IndexStatus: 1,
		UniqueID: model.FrameUniqueID{
			DocType: model.FrameDocTypeAnswer,
			Id:      int64(rand.Intn(50000)),
		},
	}
}

func setupTestData(index *MutexIndexData, numEntries int) {
	for i := 0; i < numEntries; i++ {
		contentKey := fmt.Sprintf("key%d", i)
		index.ApplyCPData(randomCPData(contentKey, i))
	}
}

func BenchmarkSeparateGetCPAndApplyCPData(b *testing.B) {
	index := NewMutexIndexData()
	setupTestData(index, 50000)

	qpsGet := 50000
	qpsApply := 10
	duration := 10 * time.Second

	var getCPCount int64
	var getCPTime int64
	var applyCPCount int64
	var applyCPTime int64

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

				contentKey := model.FrameUniqueID{
					DocType: model.FrameDocTypeAnswer,
					Id:      int64(rand.Intn(50000)),
				}
				_ = index.GetCP(contentKey)
				elapsed := time.Since(start).Nanoseconds()

				getCPCount++
				getCPTime += elapsed
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		ticker := time.NewTicker(time.Second / time.Duration(qpsApply))
		defer ticker.Stop()

		for {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				start := time.Now()
				contentKey := fmt.Sprintf("key%d", rand.Intn(50000))
				index.ApplyCPData(randomCPData(contentKey, rand.Intn(1000)))
				elapsed := time.Since(start).Nanoseconds()

				applyCPCount++
				applyCPTime += elapsed
			}
		}
	}()

	time.Sleep(duration)
	close(stopCh)
	wg.Wait()

	fmt.Printf("GetCP - Total Calls: %d, Total Time: %d ns, Avg Time: %.2f ns\n", getCPCount, getCPTime, float64(getCPTime)/float64(getCPCount))
	fmt.Printf("ApplyCPData - Total Calls: %d, Total Time: %d ns, Avg Time: %.2f ns\n", applyCPCount, applyCPTime, float64(applyCPTime)/float64(applyCPCount))
}
