package deliverdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/go/base/redis"
)

type AdDataDBKey struct {
	Zone int64
	AdID int64
}

type AdData struct {
	Click int
}

type AdDataDB struct {
	Redis redis.Client `inject:"redis"`
	Cache cache.Cache  `inject:"cache"`
}

func (db *AdDataDB) InitKV(config map[string]string) (any, error) {
	if db.Cache.Capacity > 0 {
		return cache.NewCache(db.Cache, db)
	}
	return db, nil
}

func (db *AdDataDB) Get(ctx context.Context, key AdDataDBKey) (*AdData, error) {
	redisKey := fmt.Sprintf("ad-effect:ad:%s:%d:%d", time.Now().Format("20060102"), key.AdID, key.Zone)
	val, e := db.Redis.HGet(ctx, redisKey, "click").Result()
	if e != nil && !errors.Is(e, redis.Nil) {
		log.Errorf(ctx, "AdDataDB: hget [%s]%s", redisKey, e.Error())
		return nil, nil
	}

	if val == "" {
		return &AdData{Click: 0}, nil
	}

	click, e := strconv.ParseInt(val, 10, 64)
	if e != nil {
		log.Errorf(ctx, "AdDataDB: strconv [%s]%s", val, e.Error())
		return &AdData{Click: 0}, nil
	}

	return &AdData{Click: int(click)}, nil
}

func (db *AdDataDB) Set(ctx context.Context, key AdDataDBKey, v *AdData) error {
	panic("implement me")
}

func (db *AdDataDB) Del(ctx context.Context, key AdDataDBKey) error {
	panic("implement me")
}
