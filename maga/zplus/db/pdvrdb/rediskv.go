package pdvrdb

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type PdvrKV struct {
	Rdb redis.Client `inject:"redis"`

	cpcClueCvr   map[int64]float64
	ocpcClueCvr  map[int64]float64
	cpcOrderCvr  map[int64]float64
	ocpcOrderCvr map[int64]float64
}

func NewPdvrKV(rdb redis.Client) *PdvrKV {
	res := &PdvrKV{
		Rdb:          rdb,
		cpcClueCvr:   make(map[int64]float64),
		ocpcClueCvr:  make(map[int64]float64),
		cpcOrderCvr:  make(map[int64]float64),
		ocpcOrderCvr: make(map[int64]float64),
	}
	err := res.getData()
	if err != nil {
		log.Errorf(context.Background(), "cache ecpc_deepcvr init error: %v", err)
	}
	go res.update()
	return res
}

func (r *PdvrKV) InitKV(config map[string]string) (any, error) {
	r.cpcClueCvr = make(map[int64]float64)
	r.ocpcClueCvr = make(map[int64]float64)
	r.cpcOrderCvr = make(map[int64]float64)
	r.ocpcOrderCvr = make(map[int64]float64)

	err := r.getData()
	if err != nil {
		log.Errorf(context.Background(), "cache ecpc_deepcvr init error: %v", err)
	}
	go r.update()
	return r, nil
}

func (r *PdvrKV) Get(ctx context.Context, creativeID int64) (Value, error) {
	var res Value
	res.OCPCClueCvr = r.ocpcClueCvr[creativeID]
	res.CPCClueCvr = r.cpcClueCvr[creativeID]
	res.OCPCOrderCvr = r.ocpcOrderCvr[creativeID]
	res.CPCOrderCvr = r.cpcOrderCvr[creativeID]
	return res, nil
}

func (r *PdvrKV) Set(ctx context.Context, k int64, v Value) error {
	return nil
}

func (r *PdvrKV) Del(ctx context.Context, k int64) error {
	return nil
}

func (r *PdvrKV) update() {
	for {
		var base, ran int64 = 50, 10
		time.Sleep(time.Second * time.Duration(base+rand.Int63n(ran)))
		err := r.getData()
		if err != nil {
			log.Errorf(context.Background(), "cache ecpc_deepcvr update error: %v", err)
		}
	}
}

func (r *PdvrKV) getData() error {
	ctx := context.Background()

	tempCpcClueCvr, err := r.getRedisData(ctx, ecpcClueCPCKey)
	if err != nil {
		return err
	}
	r.cpcClueCvr = tempCpcClueCvr

	tempCpcOrderCvr, err := r.getRedisData(ctx, ecpcOrderCPCKey)
	if err != nil {
		return err
	}
	r.cpcOrderCvr = tempCpcOrderCvr

	tempOcpcClueCvr, err := r.getRedisData(ctx, ecpcClueOCPCKey)
	if err != nil {
		return err
	}
	r.ocpcClueCvr = tempOcpcClueCvr

	tempOcpcOrderCvr, err := r.getRedisData(ctx, ecpcOrderOCPCKey)
	if err != nil {
		return err
	}
	r.ocpcOrderCvr = tempOcpcOrderCvr

	return nil
}

//nolint:mnd
func (r *PdvrKV) getRedisData(ctx context.Context, redisKey string) (res map[int64]float64, err error) {
	data := make(map[int64]float64, 2000)

	fieldData, err := r.hGetAll(ctx, redisKey, 200)
	if err != nil {
		return data, fmt.Errorf("get ecpc factor by key [%s] %w", redisKey, err)
	}

	for i := 0; i < len(fieldData)-1; i += 2 {
		id, e1 := strconv.ParseInt(fieldData[i], 10, 64)
		if e1 != nil {
			log.Errorf(ctx, "parse ecpc pdvr key error by key [%s] field [%s] %s", redisKey, fieldData[i], e1.Error())
			continue
		}
		factor, e2 := strconv.ParseFloat(fieldData[i+1], 64)
		if e2 != nil {
			log.Errorf(ctx, "parse ecpc pdvr val error by key [%s] field [%s] value [%s] %s", redisKey, fieldData[i], fieldData[i], e2.Error())
			continue
		}
		data[id] = factor
	}
	return data, nil
}

func (r *PdvrKV) hGetAll(ctx context.Context, key string, count int64) ([]string, error) {
	var cursor uint64
	var e error
	ret := make([]string, 0, count)

	for e == nil {
		var values []string
		values, cursor, e = r.Rdb.HScan(ctx, key, cursor, "", count).Result()
		ret = append(ret, values...)
		if cursor == 0 {
			break
		}
	}
	return ret, e
}

const (
	ecpcClueCPCKey   = "zplus-ecpc:10001:2:0"
	ecpcClueOCPCKey  = "zplus-ecpc:10001:2:5"
	ecpcOrderCPCKey  = "zplus-ecpc:10001:1:0"
	ecpcOrderOCPCKey = "zplus-ecpc:10001:1:5"
)
