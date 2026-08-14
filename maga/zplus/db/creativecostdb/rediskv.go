package creativecostdb

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
	"github.com/chenyanchen/db"
	redis2 "github.com/go-redis/redis/v8"

	"git.in.zhihu.com/ad-engine/tower/maga/util/maps"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type RedisKV struct {
	Rdb         redis.Client                        `inject:"redis"`
	CtIdsKV     db.KV[struct{}, []string]           `inject:"ctIdsKV"`
	CreativeKV  db.KV[string, *promotion.Creative]  `inject:"creativeKV"`
	PromotionKV db.KV[string, *promotion.Promotion] `inject:"promotionKV"`
	data        map[int64]*CreativeCost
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

		if creative.IsBusPluginDomain() || creative.IsWechatPluginDomain() {
			ids = append(ids, creative.CreativeID)
		}
	}

	return ids
}

func (r *RedisKV) sync() {
	ctx := context.Background()

	ids := r.getCreatives()

	costs := r.getCreativeCostFromCache(ctx, ids)
	if len(costs) > 0 {
		r.data = costs
	}
}

func (r *RedisKV) getCreativeCostFromCache(ctx context.Context, creativeIDs []int64) map[int64]*CreativeCost {
	if len(creativeIDs) == 0 {
		return map[int64]*CreativeCost{}
	}

	creativeCosts := make(map[int64]*CreativeCost, len(creativeIDs))
	pagedIDs := slices.Paginate(creativeIDs, creativePagesize)
	for _, ids := range pagedIDs {
		tmpCosts, err := r.getWithPipeline(ctx, ids)
		if err != nil {
			log.Errorf(ctx, "[GetCreativeCostErr] err: %+v", err)
			continue
		}

		creativeCosts = maps.Merge(creativeCosts, tmpCosts)
	}
	return creativeCosts
}

func (r *RedisKV) getWithPipeline(ctx context.Context, ids []int64) (map[int64]*CreativeCost, error) {
	date := time.Now().Format("20060102")
	cmds := make([]*redis.SliceCmd, 0, len(ids))
	_, err := r.Rdb.Pipelined(ctx, func(pipeliner redis2.Pipeliner) error {
		for _, id := range ids {
			cmds = append(cmds, pipeliner.HMGet(ctx, fmt.Sprintf(creativeOcpcCostKey, date, id), costFields...))
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	resp := make(map[int64]*CreativeCost, len(ids))
	for i, cmd := range cmds {
		val, err := cmd.Result()
		if err != nil || len(val) != len(costFields) {
			continue
		}

		resp[ids[i]] = &CreativeCost{
			PcCost:  r.parseFloat64(ctx, val[0]),
			AppCost: r.parseFloat64(ctx, val[1]),
			PcConv:  r.parseInt64(ctx, val[2]),
			AppConv: r.parseInt64(ctx, val[3]),
		}
	}
	return resp, nil
}

func (r *RedisKV) parseFloat64(ctx context.Context, iCost interface{}) float64 {
	strCost, _ := iCost.(string)
	var err error
	var cost float64
	if strCost != "" {
		cost, err = strconv.ParseFloat(strCost, 64)
		if err != nil {
			log.Errorf(ctx, "[GetCostByCreativeIDs] parse total cost: %s err: %+v", strCost, err)
		}
	}

	return cost
}

func (r *RedisKV) parseInt64(ctx context.Context, iConv interface{}) int64 {
	strConv, _ := iConv.(string)
	var err error
	var conv int64
	if strConv != "" {
		conv, err = strconv.ParseInt(strConv, 10, 64)
		if err != nil {
			log.Errorf(ctx, "[GetCostByCreativeIDs] parse total conv: %s err: %+v", strConv, err)
		}
	}
	return conv
}
func (r *RedisKV) Get(ctx context.Context, creativeID int64) (*CreativeCost, error) {
	val, ok := r.data[creativeID]
	if !ok {
		return nil, db.ErrNotFound
	}
	return val, nil
}

func (r *RedisKV) Set(ctx context.Context, creativeID int64, v *CreativeCost) error {

	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, creativeID int64) error {

	panic("implement me")
}
