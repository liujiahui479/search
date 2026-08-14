package interactiondb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	memberProductFansPlayKeyFormat = "ad-effect:member-product-fansplay:%d"
	productHotTop5Key              = "ad-effect:product-hot-top5"
	productPlayTop5Key             = "ad-effect:product-play-top5"
)

type InteractionData struct {
	FansPlayNum map[int64]int64
	HotTop5     map[int64]struct{}
	PlayTop5    map[int64]struct{}
}

type RedisKV struct {
	Redis redis.Client `inject:"redis"`
}

func NewRedisKV(redis redis.Client) *RedisKV {
	return &RedisKV{Redis: redis}
}

func (r *RedisKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func (r *RedisKV) GetUserInteractionData(ctx context.Context, memberID int64) (*InteractionData, error) {
	data := &InteractionData{
		FansPlayNum: make(map[int64]int64),
		HotTop5:     make(map[int64]struct{}),
		PlayTop5:    make(map[int64]struct{}),
	}

	fansPlayData, err := r.getAllFansPlayNum(ctx, memberID)
	if err != nil {
		log.Errorf(ctx, "get all fans play num error: %v", err)
	} else {
		data.FansPlayNum = fansPlayData
	}

	hotTop5Data, err := r.getAllTop5(ctx, productHotTop5Key)
	if err != nil {
		log.Errorf(ctx, "get hot top5 error: %v", err)
	} else {
		data.HotTop5 = hotTop5Data
	}

	playTop5Data, err := r.getAllTop5(ctx, productPlayTop5Key)
	if err != nil {
		log.Errorf(ctx, "get play top5 error: %v", err)
	} else {
		data.PlayTop5 = playTop5Data
	}

	return data, nil
}

func (r *RedisKV) getAllFansPlayNum(ctx context.Context, memberID int64) (map[int64]int64, error) {
	key := fmt.Sprintf(memberProductFansPlayKeyFormat, memberID)
	fansPlayData := make(map[int64]int64, 100)

	iter := r.Redis.HScan(ctx, key, 0, "", 100).Iterator()
	for iter.Next(ctx) {

		field := iter.Val()
		if !iter.Next(ctx) {
			log.Errorf(ctx, "HScan iterator incomplete, missing value for field: %s", field)
			break
		}
		value := iter.Val()

		productUUID, err := strconv.ParseInt(field, 10, 64)
		if err != nil {
			log.Warnf(ctx, "parse product uuid error: %v, uuid: %s", err, field)
			continue
		}

		fansPlayNum, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			log.Warnf(ctx, "parse fans play num error: %v, num: %s", err, value)
			continue
		}

		fansPlayData[productUUID] = fansPlayNum
	}

	if err := iter.Err(); err != nil {
		if errors.Is(err, redis.Nil) {
			return make(map[int64]int64), nil
		}
		return nil, err
	}

	return fansPlayData, nil
}

func (r *RedisKV) getAllTop5(ctx context.Context, key string) (map[int64]struct{}, error) {
	key = fmt.Sprintf("%s:%s", key, time.Now().UTC().AddDate(0, 0, -1).Format("20060102"))
	result, err := r.Redis.SRandMemberN(ctx, key, 100).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return make(map[int64]struct{}), nil
		}
		return nil, err
	}

	top5Data := make(map[int64]struct{})
	for _, uuidStr := range result {
		uuid, err := strconv.ParseInt(uuidStr, 10, 64)
		if err != nil {
			log.Warnf(ctx, "parse uuid error: %v, uuid: %s", err, uuidStr)
			continue
		}
		top5Data[uuid] = struct{}{}
	}

	return top5Data, nil
}
