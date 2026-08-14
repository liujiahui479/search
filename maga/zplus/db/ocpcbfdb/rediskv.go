package ocpcbfdb

import (
	"context"
	"math/rand"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
)

type OcpcBfKV struct {
	Rdb    redis.Client `inject:"redis"`
	Prefix string       `inject:"prefix"`
	data   map[int64]float64
}

func NewOcpcBfKV(rdb redis.Client, prefix string) *OcpcBfKV {
	kv := &OcpcBfKV{
		Rdb:    rdb,
		Prefix: prefix,
		data:   make(map[int64]float64),
	}

	utils.SafelyGo(func() {
		for {
			kv.sync()
			time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(syncRandSeconds)) * time.Second)
		}
	}, func(err error) {
	})

	return kv
}

func (kv *OcpcBfKV) InitKV(config map[string]string) (any, error) {
	kv.data = make(map[int64]float64)
	utils.SafelyGo(
		func() {
			for {
				kv.sync()
				time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(syncRandSeconds)) * time.Second)
			}
		},
		func(err error) {
		},
	)
	return kv, nil
}

func (kv *OcpcBfKV) sync() {
	ctx := context.Background()

	data := make(map[int64]float64, maxDataCount)
	fieldData, err := kv.hscan(ctx)
	if err != nil {
		log.Errorf(ctx, "[OcpcBfKVErr] err: %+v", err)
		return
	}

	for i := 0; i < len(fieldData)-1; i += fieldGroupSize {
		id, err := strconv.ParseInt(fieldData[i], 10, 64)
		if err != nil {
			log.Errorf(ctx, "[OcpcBfKVErr] parse budget factor key error with field [%s] %+v", fieldData[i], err)
			continue
		}

		factor, err := strconv.ParseFloat(fieldData[i+1], 64)
		if err != nil {
			log.Errorf(ctx, "parse budget factor val error wutg field [%s] value [%s] %+v", fieldData[i], fieldData[i], err)
			continue
		}
		data[id] = factor
	}
	kv.data = data
}

func (kv *OcpcBfKV) hscan(ctx context.Context) (result []string, err error) {
	var (
		key    = kv.Prefix + time.Now().Format("20060102")
		cursor uint64
	)
	result = make([]string, 0, scanCount)

	for err == nil {
		var values []string
		values, cursor, err = kv.Rdb.HScan(ctx, key, cursor, "", scanCount).Result()
		result = append(result, values...)
		if cursor == 0 {
			break
		}
	}
	return result, err
}

func (kv *OcpcBfKV) Get(ctx context.Context, k int64) (float64, error) {
	if factor, ok := kv.data[k]; ok {
		return factor, nil
	}
	return 1.0, nil
}

func (kv *OcpcBfKV) Set(ctx context.Context, k int64, v float64) error {

	panic("implement me")
}

func (kv *OcpcBfKV) Del(ctx context.Context, k int64) error {

	panic("implement me")
}
