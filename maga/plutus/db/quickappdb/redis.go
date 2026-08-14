package quickappdb

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type QuickCVRDB struct {
	RDB   redis.Client `inject:"redis"`
	Cache cache.Cache  `inject:"cache"`
}

func (qc *QuickCVRDB) InitKV(_ map[string]string) (any, error) {
	if qc.Cache.Capacity > 0 {
		return cache.NewCache(qc.Cache, qc)
	}
	return qc, nil
}

func (qc *QuickCVRDB) Get(ctx context.Context, key CVRKey) (*CVRData, error) {
	redisKey := strings.ToLower(key.Key)
	fields := []string{"view_count", "click_count", "activate_count"}
	if key.Type == 2 {
		fields = []string{"view", "click", "app_ar_success"}
		redisKey = key.Key
	}
	if key.Type == 0 {
		log.Errorf(ctx, "quick type error hmget [%s] fields: %v, type: %d", key.Key, fields, key.Type)
	}

	values, e := qc.RDB.HMGet(ctx, redisKey, fields...).Result()
	if e != nil {
		if !errors.Is(e, redis.Nil) {
			log.Errorf(ctx, "quick cvr hmget [%s] error[%s]", key.Key, e.Error())
		}
		return nil, e
	}

	if len(values) != 3 {
		return nil, fmt.Errorf("quick cvr hmget %d != 3, %v", len(values), values)
	}

	return &CVRData{
		View:     qc.toInt64(values[0]),
		Click:    qc.toInt64(values[1]),
		Activate: qc.toInt64(values[2]),
		Priority: key.Priority,
	}, nil
}

func (qc *QuickCVRDB) toInt64(val interface{}) int64 {
	if val == nil {
		return 0
	}
	return cast.ToInt64(val)
}

func (qc *QuickCVRDB) Set(_ context.Context, _ CVRKey, _ *CVRData) error {
	panic("implement me, quick cvr db")
}

func (qc *QuickCVRDB) Del(_ context.Context, _ CVRKey) error {
	panic("implement me, quick cvr db")
}
