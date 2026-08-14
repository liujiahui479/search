package creativeocpccostdb

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/v2/datetime"

	"git.in.zhihu.com/ad-engine/tower/maga/util/maps"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type RedisKV struct {
	Rdb         redis.Client                        `inject:"redis"`
	CtIdsKV     db.KV[struct{}, []string]           `inject:"ctIdsKV"`
	CreativeKV  db.KV[string, *promotion.Creative]  `inject:"creativeKV"`
	PromotionKV db.KV[string, *promotion.Promotion] `inject:"promotionKV"`
	data        map[int64]float64
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	r.sync()
	utils.SafelyGo(func() {
		for {
			time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(synIntervalRandSeconds)) * time.Second)
			r.sync()
		}
	}, func(err error) {
	})
	return r, nil
}

func NewRedisKV(
	rdb redis.Client,
	ctIdsKV db.KV[struct{}, []string],
	creativeKV db.KV[string, *promotion.Creative],
	promotionKV db.KV[string, *promotion.Promotion],
) *RedisKV {
	kv := &RedisKV{
		Rdb:         rdb,
		CtIdsKV:     ctIdsKV,
		CreativeKV:  creativeKV,
		PromotionKV: promotionKV,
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

func (r *RedisKV) sync() {
	ctx := context.Background()

	ids := r.getCreatives()

	creativeCosts, err := r.paginateGetFromRedis(ctx, ids)
	if err != nil {
		log.Errorf(ctx, "[CreativeOcpcCostDBErr] read from cache err: %+v", err)
		return
	}

	costProps := r.calculateCostProp(creativeCosts)
	r.data = costProps
}

func (r *RedisKV) getCreatives() []int64 {
	ctx := context.Background()
	ids := make([]int64, 0, maxCreativesCount)

	ctIds, _ := r.CtIdsKV.Get(ctx, struct{}{})
	for _, ctID := range ctIds {
		creative, _ := r.CreativeKV.Get(ctx, ctID)
		if creative == nil {
			continue
		}

		promotion, _ := r.PromotionKV.Get(ctx, creative.PID)
		if promotion == nil {
			continue
		}

		if promotion.SearchUniversalAdvertising == canSearchUniversalOcpc {
			ids = append(ids, creative.CreativeID)
		}
	}

	return ids
}

func (r *RedisKV) paginateGetFromRedis(ctx context.Context, creativeIDs []int64) (map[int64]string, error) {
	if len(creativeIDs) == 0 {
		return map[int64]string{}, nil
	}

	creativeCosts := make(map[int64]string, len(creativeIDs))
	pagedIDs := slices.Paginate(creativeIDs, creativePagesize)
	for _, ids := range pagedIDs {

		costs, err := r.getFromRedis(ctx, ids)
		if err != nil {
			return nil, err
		}

		creativeCosts = maps.Merge(creativeCosts, costs)
	}
	return creativeCosts, nil
}

func (r *RedisKV) getFromRedis(ctx context.Context, creativeIDs []int64) (map[int64]string, error) {
	if len(creativeIDs) == 0 {
		return map[int64]string{}, nil
	}

	date := datetime.GetNowDate()

	keys := make([]string, 0, len(creativeIDs))
	for _, id := range creativeIDs {
		keys = append(keys, fmt.Sprintf(creativeOcpcCostKey, id, date))
	}

	result, err := r.Rdb.MGet(ctx, keys...).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return map[int64]string{}, nil
		}
		return nil, err
	}

	resp := make(map[int64]string, len(creativeIDs))
	for i := range keys {
		val := result[i]
		if val == nil {
			continue
		}

		data, ok := val.(string)
		if !ok {
			return nil, fmt.Errorf("invalid data type: %T", val)
		}

		resp[creativeIDs[i]] = data
	}

	return resp, nil
}

func (r *RedisKV) calculateCostProp(creativeCosts map[int64]string) map[int64]float64 {
	creativeCostProps := make(map[int64]float64, len(creativeCosts))
	for creativeID, cost := range creativeCosts {
		creativeCostProps[creativeID] = r.calProp(cost)
	}

	return creativeCostProps
}

func (r *RedisKV) calProp(cost string) float64 {
	defaultProp := 1.1
	if cost == "" {
		return defaultProp
	}

	var topstoryCost, searchCost float64
	var err error
	arrCost := strings.Split(cost, ",")
	if len(arrCost) >= 1 {
		topstoryCost, err = r.parseCostToFloat64(arrCost[0])
		if err != nil || topstoryCost == 0 {
			return defaultProp
		}
	}

	if len(arrCost) >= searchCostLen {
		searchCost, _ = r.parseCostToFloat64(arrCost[1])
	}

	return searchCost / topstoryCost
}

func (r *RedisKV) parseCostToFloat64(zoneCost string) (float64, error) {
	arrZoneCost := strings.Split(zoneCost, ":")
	if len(arrZoneCost) != zoneCostGroupLen {
		return 0, errors.New("zone cost len is not 2")
	}

	if arrZoneCost[1] == "" {
		return 0, errors.New("zone cost is empty string")
	}

	return strconv.ParseFloat(arrZoneCost[1], 64)
}

func (r *RedisKV) Get(ctx context.Context, creativeID int64) (float64, error) {
	val, ok := r.data[creativeID]
	if !ok {
		return 0, db.ErrNotFound
	}
	return val, nil
}

func (r *RedisKV) Set(ctx context.Context, creativeID int64, v float64) error {

	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, creativeID int64) error {

	panic("implement me")
}
