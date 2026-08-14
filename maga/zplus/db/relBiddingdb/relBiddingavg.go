package relBiddingdb

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
)

type RelBiddingAvg struct {
	Rdb    redis.Client `inject:"redis"`
	Prefix string       `inject:"redisKey"`
	data   map[int64]float64
}

const (
	maxDataCount        = 10000
	scanCount           = 2000
	fieldGroupSize      = 2
	syncIntervalSeconds = 50
	syncRandSeconds     = 10
)

func NewRelBiddingAvg(rdb redis.Client, prefix string) *RelBiddingAvg {
	kv := &RelBiddingAvg{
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

func (kv *RelBiddingAvg) InitKV(config map[string]string) (any, error) {
	utils.SafelyGo(func() {
		for {
			kv.sync()
			time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(syncRandSeconds)) * time.Second)
		}
	}, func(err error) {})

	return kv, nil
}

func (kv *RelBiddingAvg) sync() {
	ctx := context.Background()
	data := make(map[int64]float64, maxDataCount)
	fieldData, err := kv.hscan(ctx)
	if err != nil {
		log.Errorf(ctx, "[RelBiddingAvgErr] err: %+v", err)
		return
	}

	for i := 0; i < len(fieldData)-1; i += fieldGroupSize {
		id, err := strconv.ParseInt(fieldData[i], 10, 64)
		if err != nil {
			log.Errorf(ctx, "[RelBiddingAvgErr] parse rel bidding avg key error with field [%s] %+v", fieldData[i], err)
			continue
		}

		factor, err := strconv.ParseFloat(fieldData[i+1], 64)
		if err != nil {
			log.Errorf(ctx, "parse rel bidding avg val error field [%s] value [%s] %+v", fieldData[i], fieldData[i], err)
			continue
		}
		data[id] = factor
	}
	kv.data = data
}

func (kv *RelBiddingAvg) hscan(ctx context.Context) (result []string, err error) {
	var (
		todayKey     = kv.Prefix + time.Now().AddDate(0, 0, -1).Format("2006-01-02")
		yesterdayKey = kv.Prefix + time.Now().AddDate(0, 0, -2).Format("2006-01-02")
		cursor       uint64
		values       []string
		scanLimit    = int64(2000)
		scanCount    = int64(10000)
	)

	result = make([]string, 0, scanCount)

	todayExists, err := kv.Rdb.Exists(ctx, todayKey).Result()
	if err != nil {
		return nil, err
	}

	yesterdayExists, err := kv.Rdb.Exists(ctx, yesterdayKey).Result()
	if err != nil {
		return nil, err
	}

	if todayExists == 0 && yesterdayExists == 0 {
		log.Errorf(ctx, "Neither todayKey nor yesterdayKey exists: %v, %v", todayKey, yesterdayKey)
		return nil, fmt.Errorf("keys do not exist")
	}

	var useKey string = todayKey
	if todayExists == 0 {
		useKey = yesterdayKey
	}

	for {
		values, cursor, err = kv.Rdb.HScan(ctx, useKey, cursor, "", scanLimit).Result()
		if err != nil {
			return nil, err
		}

		result = append(result, values...)
		if cursor == 0 {
			break
		}
	}

	return result, nil
}

func (kv *RelBiddingAvg) Get(ctx context.Context, id int64) (float64, error) {
	if avg, ok := kv.data[id]; ok {
		return avg, nil
	}
	return 1.0, nil
}

func (kv *RelBiddingAvg) Set(ctx context.Context, id int64, avg float64) error {

	panic("implement me")
}

func (kv *RelBiddingAvg) Del(ctx context.Context, id int64) error {

	panic("implement me")
}
