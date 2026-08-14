package ctidsdb

import (
	"context"
	"math/rand"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
)

type CtIdsKV struct {
	Rdb  redis.Client `inject:"redis"`
	data []string
}

func (kv *CtIdsKV) InitKV(config map[string]string) (any, error) {
	kv.sync()
	utils.SafelyGo(func() {
		for {
			time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(synIntervalRandSeconds)) * time.Second)
			kv.sync()
		}
	}, func(err error) {
	})
	return kv, nil

}

func NewCtIdsKV(rdb redis.Client) *CtIdsKV {
	kv := &CtIdsKV{
		Rdb: rdb,
	}

	kv.sync()
	utils.SafelyGo(func() {
		for {
			time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(synIntervalRandSeconds)) * time.Second)
			kv.sync()
		}
	}, func(err error) {
	})
	return kv
}

func (kv *CtIdsKV) sync() {
	ctx := context.Background()
	ids, err := kv.getProcessingIDs(ctx)
	if err != nil {
		log.Errorf(ctx, "[CreativeIdsKVErr] get processing ids err: %+v", err)
		return
	}

	kv.data = ids
}

func (kv *CtIdsKV) getProcessingIDs(ctx context.Context) ([]string, error) {
	ids := make([]string, 0, maxProcessingCount)
	var cursor uint64
	for {
		processingIDs, newCursor, err := kv.Rdb.SScan(ctx, processingKey, cursor, "", sscanCount).Result()
		if err != nil {
			return ids, err
		}

		ids = append(ids, processingIDs...)
		if newCursor == 0 {
			break
		}

		cursor = newCursor
	}

	return ids, nil
}

func (kv *CtIdsKV) Get(ctx context.Context, key struct{}) ([]string, error) {
	return kv.data, nil
}

func (kv *CtIdsKV) Set(ctx context.Context, key struct{}, val []string) error {
	return nil
}

func (kv *CtIdsKV) Del(ctx context.Context, key struct{}) error {
	return nil
}
