package repeatraitodb

import (
	"context"
	"math/rand"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
)

const (
	scanCount           = 200
	fieldGroupSize      = 2
	syncIntervalSeconds = 50
	syncRandSeconds     = 10
	dataMaxCount        = 2000
)

type RedisKV struct {
	Rdb       redis.Client `inject:"redis"`
	ratioData map[int64]float64
	RatioKey  string `inject:"redisKey"`
}

func NewRedisKV(redis redis.Client, key string) *RedisKV {
	kv := &RedisKV{Rdb: redis, RatioKey: key}

	kv.syncData()
	utils.SafelyGo(func() {
		for {
			time.Sleep(time.Second * time.Duration(syncIntervalSeconds+rand.Int63n(syncRandSeconds)))
			kv.syncData()
		}
	}, func(err error) {
	})
	return kv
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func (r *RedisKV) syncData() {
	ctx := context.Background()
	data := make(map[int64]float64, dataMaxCount)
	fieldData, err := r.hscan(ctx)
	if err != nil {
		log.Errorf(ctx, "[repeatRaitoErr] hscan err: %+v", err)
		return
	}

	for i := 0; i < len(fieldData)-1; i += fieldGroupSize {
		id, e1 := strconv.ParseInt(fieldData[i], 10, 64)
		if e1 != nil {
			log.Errorf(ctx, "[repeatRaitoErr] parse repeat ratio key error by key [%s] field [%s] %s", r.RatioKey, fieldData[i], e1.Error())
			continue
		}
		factor, e2 := strconv.ParseFloat(fieldData[i+1], 64)
		if e2 != nil {
			log.Errorf(ctx, "[repeatRaitoErr] parse repeat ratio val error by key [%s] field [%s] value [%s] %s", r.RatioKey, fieldData[i], fieldData[i], e2.Error())
			continue
		}
		data[id] = factor
	}

	r.ratioData = data
}

func (r *RedisKV) hscan(ctx context.Context) ([]string, error) {
	var cursor uint64
	var e error
	ret := make([]string, 0, scanCount)

	for e == nil {
		var values []string
		values, cursor, e = r.Rdb.HScan(ctx, r.RatioKey, cursor, "", scanCount).Result()
		ret = append(ret, values...)
		if cursor == 0 {
			break
		}
	}
	return ret, e
}

func (r *RedisKV) Get(ctx context.Context, k int64) (float64, error) {
	if ratio, ok := r.ratioData[k]; ok {
		return ratio, nil
	}
	return 1, nil
}

func (r *RedisKV) Set(ctx context.Context, k int64, v float64) error {

	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, k int64) error {

	panic("implement me")
}
