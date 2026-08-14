package userdatadb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/maypok86/otter/v2"
	"github.com/spf13/cast"
	"golang.org/x/sync/singleflight"
)

const redisKeyFormat = "ad-effect:ad-advertiser:%s:%d"

type RedisKV struct {
	Redis               redis.Client     `inject:"Redis"`
	Ray                 *tokendb.MysqlKV `inject:"tokenKV"`
	CacheConf           cache.Cache      `inject:"cache"`
	NextRetainCacheConf cache.Cache      `inject:"nextRetainCache"`

	data            map[int64]*UserData
	yesterdayData   map[int64]*UserData
	userCache       *otter.Cache[int64, *UserData]
	nextRetainCache *otter.Cache[int64, float64]
	sf              singleflight.Group
}

func (r *RedisKV) InitKV(c map[string]string) (any, error) {
	opt := &otter.Options[int64, *UserData]{
		MaximumSize:      r.CacheConf.Capacity,
		ExpiryCalculator: otter.ExpiryWriting[int64, *UserData](time.Duration(r.CacheConf.TTL) * time.Second),
		InitialCapacity:  5000,
	}
	uc, err := otter.New(opt)
	if err != nil {
		return nil, err
	}
	r.userCache = uc

	nrc, err := otter.New(&otter.Options[int64, float64]{
		MaximumSize:      r.NextRetainCacheConf.Capacity,
		ExpiryCalculator: otter.ExpiryWriting[int64, float64](time.Duration(r.NextRetainCacheConf.TTL) * time.Second),
		InitialCapacity:  1000,
	})
	if err != nil {
		return nil, err
	}
	r.nextRetainCache = nrc

	tm := time.Now()
	if data, e := r.load(context.Background(), tm); e != nil {
		return r, e
	} else {
		r.data = data
	}

	if data, e := r.load(context.Background(), tm.AddDate(0, 0, -1)); e != nil {
		return r, e
	} else {
		r.yesterdayData = data
	}

	go r.sync(context.Background())
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, id int64, conf *tokendb.UserDeliverConf) (*UserData, error) {
	return r.data[id], nil
}

func (r *RedisKV) GetYesterdayData(ctx context.Context, id int64, conf *tokendb.UserDeliverConf) (*UserData, error) {
	return r.yesterdayData[id], nil
}

func (r *RedisKV) GetByID(ctx context.Context, id int64, conv string) *UserData {
	if conv == "" {
		conv = "install"
	}
	if v := r.data[id]; v != nil {
		return v
	}
	if v, ok := r.userCache.GetIfPresent(id); ok {
		return v
	}
	go r.fetchAndCacheUser(id, conv)
	return nil
}

func (r *RedisKV) NextRetainRate(ctx context.Context, id int64) (float64, bool) {
	halfTTL := time.Duration(r.NextRetainCacheConf.TTL) * time.Second / 2
	if entry, ok := r.nextRetainCache.GetEntry(id); ok {
		if halfTTL > 0 && entry.ExpiresAfter() < halfTTL {
			go r.fetchAndCacheNextRetain(context.Background(), id)
		}
		return entry.Value, true
	}
	return r.fetchAndCacheNextRetain(ctx, id)
}

func (r *RedisKV) fetchAndCacheNextRetain(ctx context.Context, id int64) (float64, bool) {
	sfKey := fmt.Sprintf("next_retain:%d", id)
	v, err, _ := r.sf.Do(sfKey, func() (any, error) {
		nextRetainStr, err := r.Redis.HGet(ctx, r.redisKey(id, time.Now()), "next_retain").Result()
		if err != nil {
			if !errors.Is(err, redis.Nil) {
				log.Errorf(ctx, "userdatadb: next_retain user[%d] fetch from redis error: %s", id, err.Error())
			}
			return nil, err
		}
		yesterdayResult, err := r.Redis.HMGet(ctx, r.yesterdayRedisKey(id), "install", "launch").Result()
		if err != nil {
			if !errors.Is(err, redis.Nil) {
				log.Errorf(ctx, "userdatadb: yesterday install/launch user[%d] fetch from redis error: %s", id, err.Error())
			}
			return nil, err
		}
		if len(yesterdayResult) != 2 {
			log.Errorf(ctx, "userdatadb: yesterday install/launch user[%d] unexpected result length: %d", id, len(yesterdayResult))
			return nil, nil
		}
		install := cast.ToFloat64(yesterdayResult[0])
		if install == 0 {
			install = cast.ToFloat64(yesterdayResult[1])
		}
		if install == 0 {
			return nil, nil
		}
		rate := cast.ToFloat64(nextRetainStr) / install
		r.nextRetainCache.Set(id, rate)
		return rate, nil
	})
	if err != nil || v == nil {
		return 0, false
	}
	return v.(float64), true
}

func (r *RedisKV) fetchAndCacheUser(id int64, conv string) {
	ctx := context.Background()
	sfKey := fmt.Sprintf("%d:%s", id, conv)
	r.sf.Do(sfKey, func() (any, error) {
		data, err := r.get(ctx, id, &tokendb.UserDeliverConf{ID: id, Conv: conv}, time.Now())
		if err != nil {
			log.Errorf(ctx, "userdatadb: user[%d] conv[%s] fetch from redis error: %s", id, conv, err.Error())
			return nil, err
		}
		r.userCache.Set(id, data)
		return nil, nil
	})
}

func (r *RedisKV) sync(ctx context.Context) {
	for {
		time.Sleep(time.Second * 10)

		tm := time.Now()

		if data, e := r.load(ctx, tm); e != nil {
			log.Errorf(ctx, "userdatadb: sync load user data error: %s", e.Error())
		} else {
			r.data = data
		}

		if data, e := r.load(ctx, tm.AddDate(0, 0, -1)); e != nil {
			log.Errorf(ctx, "userdatadb: sync load yesterday user data error: %s", e.Error())
		} else {
			r.yesterdayData = data
		}

	}
}

func (r *RedisKV) load(ctx context.Context, tm time.Time) (map[int64]*UserData, error) {
	udcs := r.Ray.GetView5311()
	data := make(map[int64]*UserData, len(udcs))
	for _, udc := range udcs {
		ud, e := r.get(ctx, udc.ID, udc, tm)
		if e != nil {
			log.Errorf(ctx, "userdatadb: get user data [%d]%s", udc.ID, e.Error())
			continue
		}
		if ud == nil {
			continue
		}
		data[udc.ID] = ud
	}
	return data, nil
}

func (r *RedisKV) get(ctx context.Context, id int64, conf *tokendb.UserDeliverConf, tm time.Time) (*UserData, error) {
	fields := []string{"view", "click", "cost"}
	conv := ""
	if conf.Conv == "" {
		conv = "install"
	} else {
		conv = conf.Conv
	}

	fields = append(fields, conv, "5311_view", "5208_view", "5209_view", "cpa_view", "next_retain_cost", "5209_install")

	result, e := r.Redis.HMGet(ctx, r.redisKey(id, tm), fields...).Result()

	if e != nil {
		if !errors.Is(e, redis.Nil) {
			log.Errorf(ctx, "deliver: get user ctr and price error: %s", e.Error())
		}
		return nil, e
	}
	if len(result) != len(fields) {
		log.Errorf(ctx, "deliver: get user ctr and price error: result length is not %d, %v", len(result), result)
		return nil, errors.New("fields is lens invalid")
	}
	validData := false
	for _, r := range result {
		if r != nil {
			validData = true
		}
	}
	if !validData {
		return nil, nil
	}

	ud := &UserData{
		View:           cast.ToFloat64(result[0]),
		Click:          cast.ToFloat64(result[1]),
		Cost:           cast.ToFloat64(result[2]),
		Install:        cast.ToFloat64(result[3]),
		View5311:       cast.ToFloat64(result[4]),
		View5208:       cast.ToFloat64(result[5]),
		View5209:       cast.ToFloat64(result[6]),
		ViewCPA:        cast.ToFloat64(result[7]),
		NextRetainCost: cast.ToFloat64(result[8]),
		Install5209:    cast.ToFloat64(result[9]),
	}
	return ud, nil
}

func (r *RedisKV) redisKey(k int64, tm time.Time) string {
	return fmt.Sprintf(redisKeyFormat, tm.Format("20060102"), k)
}

func (r *RedisKV) yesterdayRedisKey(k int64) string {
	return fmt.Sprintf(redisKeyFormat, time.Now().AddDate(0, 0, -1).Format("20060102"), k)
}

func (r *RedisKV) Set(ctx context.Context, k Key, v *UserData) error {
	panic("implement me")
}

func (r *RedisKV) Del(ctx context.Context, k Key) error {
	panic("implement me")
}
